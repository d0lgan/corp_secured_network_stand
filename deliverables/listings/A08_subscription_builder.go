// Листинг А.08 — компонент SubscriptionBuilder (формирование vless://-URL)
// Из файла: internal/services/xray/subscription.go
// Версия проекта: a5426e9

package xray

import (
	"fmt"
	"net/url"
)

type URLParams struct {
	ClientUUID string
	ServerHost string
	ServerPort int
	PublicKey  string
	SNI        string
	ShortID    string
	Flow       string
	Name       string
}

func BuildVlessURL(p URLParams) string {
	q := url.Values{}
	q.Set("type", "tcp")
	q.Set("security", "reality")
	q.Set("pbk", p.PublicKey)
	q.Set("fp", "chrome")
	q.Set("sni", p.SNI)
	q.Set("sid", p.ShortID)
	q.Set("spx", "/")
	q.Set("flow", p.Flow)
	return fmt.Sprintf(
		"vless://%s@%s:%d?%s#%s",
		p.ClientUUID,
		p.ServerHost,
		p.ServerPort,
		q.Encode(),
		url.QueryEscape(p.Name),
	)
}
