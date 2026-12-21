package portfolio_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/chaanto/plaguin/sdk/e2etest"
)

const (
	codeLife  = 30 * time.Second // How long an authenticator app shows one code
	wrongCode = "000000"
)

// signedOutWithAuthenticator is the owner's client after they set up an authenticator app and signed
// out, with the app's secret.
func signedOutWithAuthenticator(t *testing.T) (*e2etest.Client, string) {
	t.Helper()
	c := startPortfolio(t)
	var setup struct{ Secret string }
	c.Expect(http.MethodPost, "/account/authenticator/setup", nil, http.StatusOK).JSON(t, &setup)
	code := e2etest.AuthenticatorCode(t, setup.Secret, time.Now())
	c.Expect(http.MethodPost, "/account/authenticator/confirm", map[string]string{"code": code}, http.StatusOK)
	c.Expect(http.MethodPost, "/auth/logout", nil, http.StatusNoContent)
	return c, setup.Secret
}

func TestPasswordAndCurrentCodeOpenTheBackoffice(t *testing.T) {
	// Given the owner's authenticator app, and the right password entered
	c, secret := signedOutWithAuthenticator(t)
	c.Login()

	// When they enter the app's code. Setting up used the current one, so this is the next.
	code := e2etest.AuthenticatorCode(t, secret, time.Now().Add(codeLife))
	c.Expect(http.MethodPost, "/auth/login/code", map[string]string{"code": code}, http.StatusOK)

	// Then the backoffice opens
	c.Expect(http.MethodGet, messagesPath, nil, http.StatusOK)
}

func TestPasswordWithAWrongCodeKeepsTheBackofficeShut(t *testing.T) {
	// Given the owner's authenticator app, and the right password entered
	c, _ := signedOutWithAuthenticator(t)
	c.Login()

	// When someone enters a wrong code
	res := c.Do(http.MethodPost, "/auth/login/code", map[string]string{"code": wrongCode})

	// Then sign-in is refused, and the messages stay out of reach
	if res.Status != http.StatusUnauthorized {
		t.Errorf("wrong code = %d %s, want 401", res.Status, res.Body)
	}
	c.Expect(http.MethodGet, messagesPath, nil, http.StatusUnauthorized)
}
