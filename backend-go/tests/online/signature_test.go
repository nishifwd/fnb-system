package online_test

import (
	"testing"

	"app/billplz"
)

// The redirect example from Billplz's own documentation.
func TestSignatureMatchesBillplzsPublishedExample(t *testing.T) {
	key := "S-s7b4yWpp9h7rrkNM1i3Z_g"
	fields := map[string]string{
		"billplz[id]":          "zq0tm2wc",
		"billplz[paid]":        "true",
		"billplz[paid_at]":     "2018-09-27 15:15:09 +0800",
		"billplz[x_signature]": "4aab095fe5a39b1d534500988f9a0cb085cd1b6d5bbb55dd4e02ea6fa102b47b",
	}

	if !billplz.Valid(key, fields) {
		t.Fatalf("expected a valid signature, computed %s", billplz.Sign(key, fields))
	}

	fields["billplz[paid]"] = "false"
	if billplz.Valid(key, fields) {
		t.Error("a changed field must fail the check")
	}
	delete(fields, "billplz[x_signature]")
	if billplz.Valid(key, fields) {
		t.Error("a missing signature must fail the check")
	}
}
