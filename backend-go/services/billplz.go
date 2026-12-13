package services

import "go.laravel.com/config"

// Billplz holds the keys for "pay now". Leave them empty and the app only offers paying at the counter.
type Billplz struct {
	APIKey        string
	CollectionID  string
	XSignatureKey string
	Sandbox       bool
	// PublicURL is where Billplz can reach this app (a tunnel or the live domain), without a trailing slash.
	PublicURL string
}

func newBillplz(env *config.Env) Billplz {
	return Billplz{
		APIKey:        env.String("BILLPLZ_API_KEY", ""),
		CollectionID:  env.String("BILLPLZ_COLLECTION_ID", ""),
		XSignatureKey: env.String("BILLPLZ_X_SIGNATURE_KEY", ""),
		Sandbox:       env.Bool("BILLPLZ_SANDBOX", true),
		PublicURL:     env.String("BILLPLZ_PUBLIC_URL", ""),
	}
}

func (b Billplz) Enabled() bool {
	return b.APIKey != "" && b.CollectionID != "" && b.XSignatureKey != "" && b.PublicURL != ""
}
