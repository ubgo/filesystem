package s3

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/ubgo/filesystem"
)

// Keys is an access key pair the application holds itself: read from its
// own encrypted store (a tenant's row in the database, a secret manager)
// rather than from the environment, for OpenWithKeys or a client built by
// hand (Provider). SessionToken is optional, for temporary credentials.
//
// Keys never print: every fmt verb, String, GoString and slog show
// keysRedacted instead of the fields, so a Keys value that reaches a log
// line or an error by accident does not leak. Read the fields only to hand
// them to the store they belong to.
type Keys struct {
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
}

// keysRedacted is what a Keys value prints in place of its fields.
const keysRedacted = "s3.Keys{[redacted]}"

// keysSource is aws.Credentials.Source for keys the application holds.
const keysSource = "ubgo/filesystem s3 keys held by the application"

// validate refuses a pair with a missing half. The message names the
// missing field, never a value.
func (k Keys) validate() error {
	switch {
	case k.AccessKeyID == "":
		return filesystem.Errorf(filesystem.CodeInvalidArgument, "s3: Keys.AccessKeyID is empty")
	case k.SecretAccessKey == "":
		return filesystem.Errorf(filesystem.CodeInvalidArgument, "s3: Keys.SecretAccessKey is empty")
	}
	return nil
}

// Provider returns a fixed aws.CredentialsProvider for the keys, for a
// client built by hand (s3.Options.Credentials). It prints as a
// placeholder like the keys themselves and needs no aws.CredentialsCache
// (whose cached value fmt would print).
func (k Keys) Provider() aws.CredentialsProvider {
	return staticCredentials{&aws.Credentials{
		AccessKeyID:     k.AccessKeyID,
		SecretAccessKey: k.SecretAccessKey,
		SessionToken:    k.SessionToken,
		Source:          keysSource,
	}}
}

// String implements fmt.Stringer without the keys.
func (Keys) String() string { return keysRedacted }

// GoString implements fmt.GoStringer without the keys.
func (Keys) GoString() string { return keysRedacted }

// Format implements fmt.Formatter, so no verb or flag reaches the fields.
func (Keys) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, keysRedacted) }

// LogValue implements slog.LogValuer without the keys.
func (Keys) LogValue() slog.Value { return slog.StringValue(keysRedacted) }
