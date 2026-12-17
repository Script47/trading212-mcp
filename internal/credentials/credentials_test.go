package credentials

import (
	"testing"
	"unicode/utf16"

	"github.com/danieljoos/wincred"
)

func TestGet(t *testing.T) {
	tmp := wincred.NewGenericCredential("trading212-mcp-test")

	var pass []byte
	encPass := utf16.Encode([]rune("passwo€rd"))

	for _, u := range encPass {
		pass = append(pass, byte(u))
		pass = append(pass, byte(u/256))
	}

	tmp.UserName = "trading212-username"
	tmp.CredentialBlob = pass

	err := tmp.Write()

	if err != nil {
		t.Fatalf("failed to write creds: %v", err)
	}

	defer tmp.Delete()

	expect := Credential{
		Username: "trading212-username",
		Password: "passwo€rd",
	}

	got, err := Get(tmp.TargetName)

	if err != nil {
		t.Fatalf("failed to get creds: %v", err)
	}

	if expect.Password != got.Password {
		t.Errorf("got %q, want %q", got.Password, expect.Password)
	}
}
