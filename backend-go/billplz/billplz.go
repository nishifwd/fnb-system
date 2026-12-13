// Package billplz creates Billplz bills for "pay now" and checks what Billplz sends back.
package billplz

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/httpclient"

	"app/services"
)

func apiURL(cfg services.Billplz) string {
	if cfg.Sandbox {
		return "https://www.billplz-sandbox.com/api/v3"
	}

	return "https://www.billplz.com/api/v3"
}

// Bill is the part of Billplz's answer we keep.
type Bill struct {
	ID         string `json:"id"`
	URL        string `json:"url"`
	Paid       bool   `json:"paid"`
	PaidAmount int64  `json:"paid_amount"`
}

type NewBill struct {
	Name, Contact, Description, Reference, CallbackURL, RedirectURL string
	Cents                                                           int64
}

// Create asks Billplz for a payment page. A contact with "@" is sent as an email, anything else as a mobile number.
func Create(ctx context.Context, cfg services.Billplz, in NewBill) (Bill, error) {
	form := url.Values{
		"collection_id": {cfg.CollectionID}, "name": {in.Name}, "amount": {strconv.FormatInt(in.Cents, 10)},
		"description": {in.Description}, "callback_url": {in.CallbackURL}, "redirect_url": {in.RedirectURL},
		"reference_1_label": {"Receipt"}, "reference_1": {in.Reference},
	}
	if strings.Contains(in.Contact, "@") {
		form.Set("email", in.Contact)
	} else {
		form.Set("mobile", in.Contact)
	}

	res, err := httpclient.BasicAuth(cfg.APIKey, "").Form(form).EnsureSuccessful().Post(ctx, apiURL(cfg)+"/bills")
	if err != nil {
		return Bill{}, err
	}

	return res.JSON[Bill]()
}

// Fetch reads one bill, used to double-check a payment when the guest comes back.
func Fetch(ctx context.Context, cfg services.Billplz, id string) (Bill, error) {
	return httpclient.BasicAuth(cfg.APIKey, "").GetJSON[Bill](ctx, apiURL(cfg)+"/bills/"+url.PathEscape(id))
}

// Cancel withdraws a bill that is still unpaid. Billplz may refuse; callers treat this as best effort.
func Cancel(ctx context.Context, cfg services.Billplz, id string) {
	_, _ = httpclient.BasicAuth(cfg.APIKey, "").Delete(ctx, apiURL(cfg)+"/bills/"+url.PathEscape(id))
}

// Sign is Billplz's X Signature: every field except the signature itself, written as name+value
// (nested names lose their brackets, so billplz[id] becomes billplzid), sorted without regard to
// case, joined with "|", then HMAC-SHA256 with the X Signature key.
func Sign(key string, fields map[string]string) string {
	parts := make([]string, 0, len(fields))
	for name, value := range fields {
		if name == "x_signature" || name == "billplz[x_signature]" {
			continue
		}
		parts = append(parts, strings.NewReplacer("[", "", "]", "").Replace(name)+value)
	}
	sort.Slice(parts, func(i, j int) bool { return strings.ToLower(parts[i]) < strings.ToLower(parts[j]) })

	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(strings.Join(parts, "|")))

	return hex.EncodeToString(mac.Sum(nil))
}

// Valid reports whether the fields carry a correct signature.
func Valid(key string, fields map[string]string) bool {
	got := fields["x_signature"]
	if got == "" {
		got = fields["billplz[x_signature]"]
	}

	return got != "" && hmac.Equal([]byte(got), []byte(Sign(key, fields)))
}
