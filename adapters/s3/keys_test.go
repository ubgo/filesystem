package s3_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/ubgo/filesystem"
	fss3 "github.com/ubgo/filesystem/adapters/s3"
)

// The planted values a leak check looks for. They are made up.
const (
	heldKeyID   = "HELDKEYEXAMPLE"
	heldSecret  = "held-very-secret-value"
	heldToken   = "held-session-token-value"
	otherKeyID  = "OTHERKEYEXAMPLE"
	otherSecret = "other-very-secret-value"
)

// TestOpenWithKeys proves two disks opened with keys the application holds
// sign with their own keys, never the process's, and that the keys leak
// through no formatting of the keys, the disk, its client or its options.
func TestOpenWithKeys(t *testing.T) {
	ctx := t.Context()
	_, bucket, proxy := fakeS3WithProxy(t)
	rec := &authRecorder{next: proxy}
	srv := httptest.NewServer(rec)
	t.Cleanup(srv.Close)
	t.Setenv("AWS_ACCESS_KEY_ID", "PROCESSKEY")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "process-secret")
	t.Setenv("AWS_CONFIG_FILE", "/nonexistent")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/nonexistent")
	u, _ := url.Parse("s3://" + bucket + "?region=auto&path_style=true&endpoint=" + url.QueryEscape(srv.URL))
	for _, k := range []fss3.Keys{
		{AccessKeyID: heldKeyID, SecretAccessKey: heldSecret, SessionToken: heldToken},
		{AccessKeyID: otherKeyID, SecretAccessKey: otherSecret},
	} {
		drv, err := fss3.OpenWithKeys(ctx, u, k)
		if err != nil {
			t.Fatal(err)
		}
		d, err := filesystem.NewDisk("tenant", drv)
		if err != nil {
			t.Fatal(err)
		}
		rec.take()
		if _, err := d.WriteBytes(ctx, "k", []byte("x"), filesystem.WriteOptions{}); err != nil {
			t.Fatal(err)
		}
		signed := rec.take()
		if len(signed) == 0 {
			t.Fatal("no request was recorded")
		}
		for _, got := range signed {
			if got != k.AccessKeyID {
				t.Errorf("signed with %q, want %q", got, k.AccessKeyID)
			}
		}
		client, _ := filesystem.As[*s3.Client](d)
		opts := client.Options()
		var logged bytes.Buffer
		slog.New(slog.NewTextHandler(&logged, nil)).Info("open", "keys", k, "disk", d)
		for idx, s := range []string{
			fmt.Sprintf("%v %+v %#v %s %q", k, k, k, k, k),
			k.String() + k.GoString(),
			logged.String(),
			fmt.Sprintf("%v %+v %#v", d, d, d),
			fmt.Sprintf("%v %+v %#v", client, client, client),
			fmt.Sprintf("%v %+v %#v", opts, opts, opts),
			fmt.Sprintf("%v %+v %#v %s", opts.Credentials, opts.Credentials, opts.Credentials, opts.Credentials),
		} {
			for _, secret := range []string{heldKeyID, heldSecret, heldToken, otherKeyID, otherSecret} {
				if i := strings.Index(s, secret); i >= 0 {
					t.Fatalf("formatting %d leaked %q: …%s…", idx, secret, s[max(0, i-200):i])
				}
			}
		}
	}
}

// TestOpenWithKeysRefusals proves held keys are exclusive with the DSN's
// own credential parameters and must be whole, and that no refusal names
// a value.
func TestOpenWithKeysRefusals(t *testing.T) {
	ctx := t.Context()
	whole := fss3.Keys{AccessKeyID: heldKeyID, SecretAccessKey: heldSecret}
	for _, c := range []struct {
		name string
		dsn  string
		keys fss3.Keys
	}{
		{"profile", "s3://b?region=auto&profile=partner", whole},
		{"access_key_env", "s3://b?region=auto&access_key_env=A&secret_key_env=B", whole},
		{"session_token_env", "s3://b?region=auto&session_token_env=T", whole},
		{"userinfo", "s3://" + heldKeyID + ":" + heldSecret + "@b?region=auto", whole},
		{"no key id", "s3://b?region=auto", fss3.Keys{SecretAccessKey: heldSecret}},
		{"no secret", "s3://b?region=auto", fss3.Keys{AccessKeyID: heldKeyID}},
	} {
		t.Run(c.name, func(t *testing.T) {
			u, err := url.Parse(c.dsn)
			if err != nil {
				t.Fatal(err)
			}
			_, err = fss3.OpenWithKeys(ctx, u, c.keys)
			var fe *filesystem.Error
			if !errors.As(err, &fe) || fe.Code != filesystem.CodeInvalidArgument {
				t.Fatalf("err = %v, want invalid_argument", err)
			}
			for _, secret := range []string{heldKeyID, heldSecret} {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("refusal %q names a value", err)
				}
			}
		})
	}
}
