package classify_test

import (
	"testing"

	"github.com/oscarala/git-leak-check/internal/classify"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  classify.Classification
	}{
		// GitHub noreply — always safe
		{
			name:  "noreply numeric",
			email: "123456789+username@users.noreply.github.com",
			want:  classify.Safe,
		},
		{
			name:  "noreply legacy",
			email: "username@users.noreply.github.com",
			want:  classify.Safe,
		},
		{
			name:  "noreply uppercase",
			email: "USER@users.noreply.github.com",
			want:  classify.Safe,
		},

		// Known private providers — warning
		{name: "gmail", email: "alice@gmail.com", want: classify.Warning},
		{name: "yahoo", email: "bob@yahoo.com", want: classify.Warning},
		{name: "hotmail", email: "carol@hotmail.com", want: classify.Warning},
		{name: "outlook", email: "dave@outlook.com", want: classify.Warning},
		{name: "icloud", email: "eve@icloud.com", want: classify.Warning},
		{name: "protonmail", email: "frank@protonmail.com", want: classify.Warning},
		{name: "gmx.de", email: "greta@gmx.de", want: classify.Warning},
		{name: "web.de", email: "hans@web.de", want: classify.Warning},
		{name: "t-online", email: "inge@t-online.de", want: classify.Warning},
		{name: "posteo", email: "joe@posteo.de", want: classify.Warning},
		{name: "tutanota", email: "kim@tutanota.com", want: classify.Warning},
		{name: "mailbox.org", email: "leo@mailbox.org", want: classify.Warning},
		{name: "fastmail", email: "mia@fastmail.com", want: classify.Warning},
		{name: "pm.me", email: "nick@pm.me", want: classify.Warning},

		// Unknown / corporate — info
		{name: "corporate", email: "dev@acme.corp", want: classify.Info},
		{name: "university", email: "phd@uni-muenchen.de", want: classify.Info},
		{name: "custom domain", email: "hello@mypersonaldomain.io", want: classify.Info},

		// Edge cases
		{name: "empty", email: "", want: classify.Info},
		{name: "no at sign", email: "notanemail", want: classify.Info},
		{name: "mixed case provider", email: "USER@Gmail.COM", want: classify.Warning},
		{name: "leading space", email: " user@gmail.com", want: classify.Warning},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classify.Classify(tt.email)
			if got != tt.want {
				t.Errorf("Classify(%q) = %q, want %q", tt.email, got, tt.want)
			}
		})
	}
}

func TestLabel(t *testing.T) {
	if classify.Label(classify.Safe) != "safe" {
		t.Error("Label(Safe) should return 'safe'")
	}
	if classify.Label(classify.Warning) == "" {
		t.Error("Label(Warning) should not be empty")
	}
	if classify.Label(classify.Info) != "info" {
		t.Error("Label(Info) should return 'info'")
	}
}
