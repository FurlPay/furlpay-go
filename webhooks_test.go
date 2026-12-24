package furlpay

import (
	"testing"
	"time"
)

func TestConstructEvent(t *testing.T) {
	const secret = "whsec_test"
	body := `{"id":"evt_1","type":"payment.settled"}`
	now := time.Now().Unix()

	tests := []struct {
		name, body, header string
		wantErr            bool
	}{
		{"valid", body, SignPayload(body, secret, now), false},
		{"tampered body", body + " ", SignPayload(body, secret, now), true},
		{"wrong secret", body, SignPayload(body, "other", now), true},
		{"expired", body, SignPayload(body, secret, now-600), true},
		{"future", body, SignPayload(body, secret, now+600), true},
		{"missing header", body, "", true},
		{"malformed header", body, "nonsense", true},
		{"invalid JSON", "{", SignPayload("{", secret, now), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			event, err := ConstructEvent([]byte(tc.body), tc.header, secret)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && event.ID != "evt_1" {
				t.Fatalf("ID = %q", event.ID)
			}
		})
	}
}
