package credentials

import (
	"fmt"
	"unicode/utf16"

	"github.com/danieljoos/wincred"
)

type Credential struct {
	Username string
	Password string
}

func Get(name string) (Credential, error) {
	creds, err := wincred.GetGenericCredential(name)

	// ErrElementNotFound to find specific error and anything else generic
	if err != nil {
		return Credential{}, fmt.Errorf(
			"failed to get credentials: %w",
			err,
		)
	}

	var uint16Creds []uint16

	for i := 0; i < len(creds.CredentialBlob); i += 2 {
		first := uint16(creds.CredentialBlob[i])
		second := uint16(creds.CredentialBlob[i+1])
		uint16Creds = append(uint16Creds, first+second*256)
	}

	runes := utf16.Decode(uint16Creds)
	secret := string(runes)

	return Credential{
		Username: creds.UserName,
		Password: secret,
	}, nil
}
