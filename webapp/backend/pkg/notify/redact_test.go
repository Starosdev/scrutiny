package notify

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

const testSecret = "S3cretValue99"

func TestLogURL(t *testing.T) {
	for raw, want := range map[string]string{
		"https://discord.com/api/webhooks/123/" + testSecret:           "https://discord.com/***",
		"https://example.com:8443/hook?token=" + testSecret:            "https://example.com:8443/***",
		"http://user:" + testSecret + "@example.com":                   "http://example.com/***",
		"smtp://user:" + testSecret + "@mail.example.com:587/?a=b":     "smtp://mail.example.com:587/***",
		"gotify://gotify.example.com/" + testSecret:                    "gotify://***",
		"pushbullet://" + testSecret:                                   "pushbullet://***",
		"apprise+tgram://123456789:" + testSecret + "/1":               "apprise+tgram://***",
		"apprise+https://hooks.slack.com/services/T0/B0/" + testSecret: "apprise+https://hooks.slack.com/***",
		"https://user:" + testSecret + "@bad host/":                    "https://***",
		testSecret: "***",
	} {
		require.Equal(t, want, logURL(raw))
	}
}

func TestRedactError(t *testing.T) {
	cause := errors.New("cause")
	_, parseErr := url.Parse("gotify://user:" + testSecret + "/x")
	require.ErrorContains(t, parseErr, testSecret)
	for name, tc := range map[string]struct {
		raw  string
		err  error
		want string
	}{
		"url in message":     {"telegram://t@telegram", fmt.Errorf("Post \"https://api.telegram.org/bot%s/send\": %w", testSecret, cause), "Post \"https://api.telegram.org/***\": cause"},
		"bare path token":    {"gotify://example.com/" + testSecret, fmt.Errorf("bad token %s: %w", testSecret, cause), "bad token ***: cause"},
		"bare host token":    {"pushbullet://" + testSecret, fmt.Errorf("bad key %s: %w", testSecret, cause), "bad key ***: cause"},
		"bare query token":   {"https://example.com/?token=" + testSecret, fmt.Errorf("bad %s: %w", testSecret, cause), "bad ***: cause"},
		"unparsable apprise": {"apprise+tgram://123456789:" + testSecret + "/1", fmt.Errorf("failed 123456789:%s: %w", testSecret, cause), "failed ***: cause"},
		"smtp keeps address": {"smtp://u:" + testSecret + "@example.com/?toaddresses=person@example.com", fmt.Errorf("rejected person@example.com %s: %w", testSecret, cause), "rejected person@example.com ***: cause"},
	} {
		t.Run(name, func(t *testing.T) {
			err := redactError(tc.raw, tc.err)
			require.EqualError(t, err, tc.want)
			require.ErrorIs(t, err, cause)
		})
	}
	require.NotContains(t, redactError("gotify://user:"+testSecret+"/x", parseErr).Error(), testSecret)
	require.NoError(t, redactError("https://example.com", nil))
}

// A failed send to every kind of target must not put the secret in the log or in the returned error.
func TestSendToUrls_HidesSecrets(t *testing.T) {
	originalExec := execCommandContext
	execCommandContext = func(ctx context.Context, _ string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "sh", "-c", `echo "cannot reach $1" >&2; exit 1`, "sh", args[len(args)-1])
	}
	t.Cleanup(func() { execCommandContext = originalExec })

	for _, raw := range []string{
		"http://127.0.0.1:1/hook/" + testSecret,
		"http://127.0.0.1:1/?token=" + testSecret,
		"gotify://127.0.0.1:1/" + testSecret + "?disabletls=yes",
		"gotify://user:" + testSecret + "/x",
		"slack://" + testSecret,
		"unknown://" + testSecret,
		"smtp://user:" + testSecret + "@127.0.0.1:1/?fromaddress=a@example.com&toaddresses=b@example.com",
		"apprise+tgram://123456789:" + testSecret + "/1",
		"apprise+https://hooks.slack.com/services/T0/B0/" + testSecret,
	} {
		t.Run(logURL(raw), func(t *testing.T) {
			var out bytes.Buffer
			logger := logrus.New()
			logger.SetOutput(&out)
			logger.SetLevel(logrus.DebugLevel)
			n := Notify{Logger: logger, Payload: Payload{Subject: "s", Message: "m"}}
			err := n.SendToUrls([]string{raw})
			require.Error(t, err)
			require.NotContains(t, err.Error(), testSecret)
			require.NotEmpty(t, out.String())
			require.NotContains(t, out.String(), testSecret)
		})
	}
}
