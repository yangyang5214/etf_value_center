package notify

import (
	"context"
	"fmt"
	"html"
	"log"
	"strings"
	"time"

	"github.com/beer/etf_value_center/internal/email"
	"github.com/beer/etf_value_center/internal/hidden"
	"github.com/beer/etf_value_center/internal/models"
	"github.com/beer/etf_value_center/internal/store"
)

const peHistLowPct = 0.05

type Weekly struct {
	store          *store.Store
	mailer         *email.Mailer
	publicURL      string
	loc            *time.Location
	hiddenIndexSet map[string]struct{}
}

func NewWeekly(st *store.Store, mailer *email.Mailer, publicURL string, loc *time.Location, hiddenIndexCodes []string) *Weekly {
	publicURL = strings.TrimRight(strings.TrimSpace(publicURL), "/")
	return &Weekly{
		store:          st,
		mailer:         mailer,
		publicURL:      publicURL,
		loc:            loc,
		hiddenIndexSet: hidden.NewSet(hiddenIndexCodes),
	}
}

func (w *Weekly) SendFridayDigest(ctx context.Context) {
	if w == nil || w.mailer == nil {
		return
	}
	subs, err := w.store.ListVerifiedSubscribers(ctx)
	if err != nil {
		log.Printf("weekly digest: list subscribers: %v", err)
		return
	}
	if len(subs) == 0 {
		log.Printf("weekly digest: no verified subscribers")
		return
	}

	items, err := w.store.ListPEExtremeLow(ctx, peHistLowPct)
	if err != nil {
		log.Printf("weekly digest: list indices: %v", err)
		return
	}
	items = hidden.FilterValuations(items, w.hiddenIndexSet)

	dataDate := ""
	for _, it := range items {
		if it.DataDate > dataDate {
			dataDate = it.DataDate
		}
	}
	if dataDate == "" {
		updatedAt, _ := w.store.LatestUpdatedAt(ctx)
		if !updatedAt.IsZero() {
			dataDate = updatedAt.In(w.loc).Format("2006-01-02")
		}
	}

	subject := "【指数估值雷达】周五定投参考 · 历史最低5%区间"
	for _, sub := range subs {
		plain, htmlBody := w.buildBodies(items, dataDate, sub.UnsubscribeToken)
		if err := w.mailer.Send(sub.Email, subject, plain, htmlBody); err != nil {
			log.Printf("weekly digest: send to %s: %v", sub.Email, err)
			continue
		}
		if err := w.store.TouchSubscriberSent(ctx, sub.Email); err != nil {
			log.Printf("weekly digest: touch sent %s: %v", sub.Email, err)
		}
	}
	log.Printf("weekly digest: sent to %d subscribers, %d extreme-low indices", len(subs), len(items))
}

func (w *Weekly) buildBodies(items []models.IndexValuation, dataDate, unsubToken string) (string, string) {
	var plainLines, htmlRows []string
	plainLines = append(plainLines, "每周五定投参考（近 10 年 PE 历史最低 5% 区间）")
	if dataDate != "" {
		plainLines = append(plainLines, "数据日期："+dataDate)
	}
	plainLines = append(plainLines, "")

	if len(items) == 0 {
		plainLines = append(plainLines, "本周暂无处于近 10 年历史最低 5% 区间的指数。")
	} else {
		plainLines = append(plainLines, "建议关注定投的指数：")
		for _, it := range items {
			line := fmt.Sprintf("- %s（%s） PE=%.2f，PE百分位=%.1f%%",
				it.Name, it.IndexCode, it.PE, it.PEPercentile*100)
			plainLines = append(plainLines, line)
			htmlRows = append(htmlRows, fmt.Sprintf(
				"<tr><td>%s</td><td><code>%s</code></td><td>%.2f</td><td>%.1f%%</td></tr>",
				html.EscapeString(it.Name), html.EscapeString(it.IndexCode), it.PE, it.PEPercentile*100))
		}
	}

	unsub := w.unsubLink(unsubToken)
	plainLines = append(plainLines, "", "仅供参考，不构成投资建议。", "退订："+unsub)

	htmlList := "<p>本周暂无处于近 10 年历史最低 5% 区间的指数。</p>"
	if len(htmlRows) > 0 {
		htmlList = "<table border=\"1\" cellpadding=\"8\" cellspacing=\"0\" style=\"border-collapse:collapse\">" +
			"<thead><tr><th>指数</th><th>代码</th><th>PE</th><th>PE百分位</th></tr></thead><tbody>" +
			strings.Join(htmlRows, "") + "</tbody></table>"
	}

	htmlBody := fmt.Sprintf(`<!DOCTYPE html><html lang="zh-CN"><body style="font-family:sans-serif;line-height:1.5">
<p>每周五定投参考（近 10 年 PE 历史最低 5%% 区间）</p>
%s
<p>%s</p>
<p style="color:#666;font-size:13px">仅供参考，不构成投资建议。<br/>退订：<a href="%s">点击退订</a></p>
</body></html>`,
		dateLineHTML(dataDate), htmlList, html.EscapeString(unsub))

	return strings.Join(plainLines, "\n"), htmlBody
}

func dateLineHTML(dataDate string) string {
	if dataDate == "" {
		return ""
	}
	return "<p>数据日期：" + html.EscapeString(dataDate) + "</p>"
}

func (w *Weekly) unsubLink(token string) string {
	if w.publicURL == "" {
		return "/subscribe/unsubscribe?token=" + token
	}
	return w.publicURL + "/subscribe/unsubscribe?token=" + token
}

func (w *Weekly) VerifyLink(token string) string {
	if w.publicURL == "" {
		return "/subscribe/verify?token=" + token
	}
	return w.publicURL + "/subscribe/verify?token=" + token
}

func (w *Weekly) SendVerificationEmail(to, verifyToken string) error {
	if w == nil || w.mailer == nil {
		return fmt.Errorf("mailer not configured")
	}
	link := w.VerifyLink(verifyToken)
	subject := "【指数估值雷达】请验证邮箱以完成订阅"
	plain := fmt.Sprintf("感谢订阅指数估值雷达周五定投提醒。\n\n请点击以下链接验证邮箱（24 小时内有效）：\n%s\n\n如非本人操作请忽略此邮件。", link)
	htmlBody := fmt.Sprintf(`<!DOCTYPE html><html lang="zh-CN"><body style="font-family:sans-serif">
<p>感谢订阅<strong>指数估值雷达</strong>周五定投提醒。</p>
<p><a href="%s">点击验证邮箱</a>（24 小时内有效）</p>
<p style="color:#666;font-size:13px">如非本人操作请忽略此邮件。</p>
</body></html>`, html.EscapeString(link))
	return w.mailer.Send(to, subject, plain, htmlBody)
}

func (w *Weekly) SendUnsubscribeEmail(to, unsubToken string) error {
	if w == nil || w.mailer == nil {
		return fmt.Errorf("mailer not configured")
	}
	link := w.unsubLink(unsubToken)
	subject := "【指数估值雷达】退订周五定投提醒"
	plain := fmt.Sprintf("您正在退订指数估值雷达周五定投提醒。\n\n确认退订请点击：\n%s\n\n如非本人操作请忽略此邮件。", link)
	htmlBody := fmt.Sprintf(`<!DOCTYPE html><html lang="zh-CN"><body style="font-family:sans-serif">
<p>您正在退订<strong>指数估值雷达</strong>周五定投提醒。</p>
<p><a href="%s">点击确认退订</a></p>
<p style="color:#666;font-size:13px">如非本人操作请忽略此邮件。</p>
</body></html>`, html.EscapeString(link))
	return w.mailer.Send(to, subject, plain, htmlBody)
}
