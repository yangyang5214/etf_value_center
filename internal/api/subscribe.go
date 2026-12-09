package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"html"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/beer/etf_value_center/internal/email"
	"github.com/beer/etf_value_center/internal/notify"
	"github.com/beer/etf_value_center/internal/store"
)

type SubscribeService struct {
	store   *store.Store
	weekly  *notify.Weekly
	mailer  *email.Mailer
	loc     *time.Location
	enabled bool
}

func NewSubscribeService(st *store.Store, weekly *notify.Weekly, mailer *email.Mailer, loc *time.Location) *SubscribeService {
	return &SubscribeService{
		store:   st,
		weekly:  weekly,
		mailer:  mailer,
		loc:     loc,
		enabled: mailer != nil && weekly != nil,
	}
}

func (s *SubscribeService) Mount(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/subscribe", s.requestVerification)
	mux.HandleFunc("GET /api/subscribe/status", s.subscriptionStatus)
	mux.HandleFunc("POST /api/subscribe/unsubscribe", s.requestUnsubscribe)
	mux.HandleFunc("GET /subscribe/verify", s.verifyPage)
	mux.HandleFunc("GET /subscribe/unsubscribe", s.unsubscribePage)
}

func (s *SubscribeService) subscriptionStatus(w http.ResponseWriter, r *http.Request) {
	addr, err := normalizeEmailAddress(r.URL.Query().Get("email"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, errBadRequest("邮箱格式不正确"))
		return
	}
	lookup, err := s.store.GetSubscriberByEmail(r.Context(), addr)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	payload := map[string]any{
		"email":  addr,
		"status": lookup.Status,
	}
	if lookup.VerifiedAt != nil {
		payload["verified_at"] = lookup.VerifiedAt.UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *SubscribeService) requestVerification(w http.ResponseWriter, r *http.Request) {
	if !s.enabled {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "邮件订阅暂未启用，请检查服务器 ~/.email 配置",
		})
		return
	}
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadRequest("invalid json body"))
		return
	}
	addr, err := normalizeEmailAddress(body.Email)
	if err != nil {
		writeErr(w, http.StatusBadRequest, errBadRequest("邮箱格式不正确"))
		return
	}

	ctx := r.Context()
	now := time.Now().In(s.loc)
	verifyToken, err := randomHex(32)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	unsubToken, err := randomHex(32)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	expires := now.Add(24 * time.Hour)

	allowed, err := s.store.UpsertPendingSubscriber(ctx, addr, verifyToken, unsubToken, expires, now)
	if store.IsAlreadyVerified(err) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "verified", "message": "该邮箱已完成订阅"})
		return
	}
	if store.IsRateLimited(err) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "验证邮件发送过于频繁，请稍后再试",
		})
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if !allowed {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "请稍后再试"})
		return
	}

	if err := s.weekly.SendVerificationEmail(addr, verifyToken); err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "pending",
		"message": "验证邮件已发送，请在 24 小时内点击邮件中的链接完成订阅",
	})
}

func (s *SubscribeService) verifyPage(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	ctx := r.Context()
	now := time.Now()

	var title, msg string
	var verifiedEmail string
	ok := false
	if token == "" {
		title = "验证失败"
		msg = "缺少验证参数"
	} else {
		emailAddr, err := s.store.VerifySubscriberByToken(ctx, token, now)
		switch {
		case store.IsInvalidToken(err):
			title = "验证失败"
			msg = "链接无效或已使用"
		case store.IsTokenExpired(err):
			title = "验证失败"
			msg = "链接已过期，请回到网站重新订阅"
		case err != nil:
			title = "验证失败"
			msg = "服务器错误，请稍后重试"
		default:
			ok = true
			verifiedEmail = emailAddr
			title = "订阅成功"
			msg = "邮箱 " + emailAddr + " 已验证。每周五 9:00 将收到「历史最低 3% 区间」定投参考邮件。"
		}
	}
	var unsubToken string
	if ok && verifiedEmail != "" {
		unsubToken, _ = s.store.UnsubscribeTokenForVerifiedEmail(ctx, verifiedEmail)
	}
	writeSimplePage(w, title, msg, ok, verifiedEmail, unsubToken)
}

func (s *SubscribeService) requestUnsubscribe(w http.ResponseWriter, r *http.Request) {
	if !s.enabled {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "邮件订阅暂未启用，请检查服务器 ~/.email 配置",
		})
		return
	}
	var body struct {
		Email string `json:"email"`
		Token string `json:"token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, errBadRequest("invalid json body"))
		return
	}
	token := strings.TrimSpace(body.Token)
	if token != "" {
		ok, err := s.store.UnsubscribeByToken(r.Context(), token)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if !ok {
			writeErr(w, http.StatusNotFound, errBadRequest("退订失败：链接无效或订阅不存在"))
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{
			"status":  "unsubscribed",
			"message": "已退订周五定投提醒",
		})
		return
	}

	addr, err := normalizeEmailAddress(body.Email)
	if err != nil {
		writeErr(w, http.StatusBadRequest, errBadRequest("邮箱格式不正确"))
		return
	}
	ctx := r.Context()
	now := time.Now().In(s.loc)
	unsubToken, err := s.store.UnsubscribeTokenForVerifiedEmail(ctx, addr)
	if store.IsInvalidToken(err) {
		writeErr(w, http.StatusNotFound, errBadRequest("该邮箱尚未完成订阅"))
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	allowed, err := s.store.SubscriberEmailRequestAllowed(ctx, addr, now)
	if err != nil {
		if store.IsRateLimited(err) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "退订邮件发送过于频繁，请稍后再试",
			})
			return
		}
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if !allowed {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "退订邮件发送过于频繁，请稍后再试",
		})
		return
	}
	if err := s.weekly.SendUnsubscribeEmail(addr, unsubToken); err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	_ = s.store.TouchSubscriberEmailRequest(ctx, addr, now)
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "email_sent",
		"message": "退订确认邮件已发送，请点击邮件中的链接完成退订",
	})
}

func (s *SubscribeService) unsubscribePage(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	ok, _ := s.store.UnsubscribeByToken(r.Context(), token)
	title := "已退订"
	msg := "您已成功退订周五定投提醒。"
	if !ok {
		title = "退订失败"
		msg = "链接无效或订阅不存在。"
	}
	writeSimplePage(w, title, msg, ok, "", "")
}

func writeSimplePage(w http.ResponseWriter, title, message string, success bool, verifiedEmail, unsubToken string) {
	cls := "warn"
	if success {
		cls = "ok"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	extra := ""
	if success && verifiedEmail != "" {
		meta := map[string]string{"email": verifiedEmail}
		if strings.TrimSpace(unsubToken) != "" {
			meta["unsubToken"] = unsubToken
		}
		metaJS, _ := json.Marshal(meta)
		extra = `<script>try{const m=` + string(metaJS) + `;localStorage.setItem("evc.subscribeEmail.v1",m.email||"");if(m.unsubToken)localStorage.setItem("evc.subscribeMeta.v1",JSON.stringify(m));}catch(e){}</script>`
	} else if success {
		extra = `<script>try{localStorage.removeItem("evc.subscribeEmail.v1");localStorage.removeItem("evc.subscribeMeta.v1");}catch(e){}</script>`
	}
	backLink := `/`
	if success && verifiedEmail != "" {
		backLink = `/?open=subscribe`
	} else if success {
		backLink = `/?open=subscribe`
	}
	_, _ = w.Write([]byte(`<!DOCTYPE html><html lang="zh-CN"><head><meta charset="UTF-8"/><meta name="viewport" content="width=device-width,initial-scale=1"/><title>` + html.EscapeString(title) + `</title><style>body{font-family:system-ui,sans-serif;max-width:520px;margin:48px auto;padding:0 16px;line-height:1.6} .ok{color:#0a9b62} .warn{color:#b45309} a{color:#2563eb}</style></head><body><h1 class="` + cls + `">` + html.EscapeString(title) + `</h1><p>` + html.EscapeString(message) + `</p><p><a href="` + backLink + `">返回指数估值雷达</a></p>` + extra + `</body></html>`))
}

func normalizeEmailAddress(raw string) (string, error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	return strings.ToLower(addr.Address), nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
