package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func signUpForm() url.Values {
	return url.Values{
		"name":                  {" Carla Suárez "},
		"email":                 {"Carla@Example.com"},
		"password":              {"secreto123"},
		"password_confirmation": {"secreto123"},
		"workspace":             {" Red Sur "},
	}
}

func loginForm(email, password string) url.Values {
	return url.Values{"email": {email}, "password": {password}}
}

func TestAuthPagesRender(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword")
	client.Get("/reset-password/abc?email=carla@example.com").AssertOK().
		AssertInertia("Auth/ResetPassword").
		AssertProp("token", "abc").
		AssertProp("email", "carla@example.com")
}

func TestVisitorsCanRegisterLogOutAndLogIn(t *testing.T) {
	client := tests.New(t)

	registered := client.Post("/register", signUpForm())
	user, err := model.Query[models.User]().WhereEq("email", "carla@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "Carla Suárez" || user.Password == "secreto123" {
		t.Errorf("name = %q, password hashed = %t", user.Name, user.Password != "secreto123")
	}
	registered.AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.Get("/dashboard").AssertRedirect("/w/1")

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")

	client.Post("/login", loginForm("CARLA@example.com", "secreto123")).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
}

func TestRegistrationErrorsAreInSpanish(t *testing.T) {
	client := tests.New(t)
	taken := client.Create(factories.User)

	client.Post("/register", url.Values{}).
		AssertInvalidMessage("name", "El campo nombre es obligatorio.").
		AssertInvalidMessage("email", "El campo correo es obligatorio.").
		AssertInvalidMessage("password", "El campo contraseña es obligatorio.").
		AssertInvalidMessage("workspace", "El campo nombre de tu red es obligatorio.")

	form := signUpForm()
	form.Set("email", taken.Email)
	form.Set("password", "corta")
	client.Post("/register", form).
		AssertInvalidMessage("email", "Ya hay una cuenta con ese correo.").
		AssertInvalid("password").
		AssertGuest()
}

func TestFailedLoginsAreInSpanishAndThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", loginForm(user.Email, "incorrecta")).
			AssertInvalidMessage("email", "El correo o la contraseña no coinciden.").
			AssertGuest()
	}
	client.Post("/login", loginForm(user.Email, "incorrecta")).
		AssertInvalidMessage("email", "Demasiados intentos. Probá de nuevo en").
		AssertGuest()
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.Post("/register", signUpForm())
	client.Post("/logout", nil)

	client.Post("/forgot-password", url.Values{"email": {"carla@example.com"}}).AssertRedirect("/forgot-password")
	emails.AssertQueued(func(_ auth.ResetPasswordEmail, email mail.QueuedEmail) bool {
		return email.HasTo("carla@example.com") && email.Subject == "Cambiá tu contraseña" &&
			strings.Contains(email.HTML, "Cambiar contraseña")
	})

	form := resetForm(t, emails)
	client.Post("/reset-password", form).AssertRedirect("/login")
	client.Post("/reset-password", form).AssertInvalidMessage("email", "El link venció o ya se usó. Pedí otro.")

	client.Post("/login", loginForm("carla@example.com", "secreto123")).AssertInvalid("email")
	client.Post("/login", loginForm("carla@example.com", "otra-clave-9")).AssertRedirect("/dashboard")
}

func TestResetLinksExpire(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.Post("/forgot-password", url.Values{"email": {user.Email}})

	client.Travel(2 * time.Hour)
	client.Post("/reset-password", resetForm(t, emails)).AssertInvalid("email")
}

func TestForgotPasswordDoesNotRevealAccounts(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/forgot-password", url.Values{"email": {"nadie@example.com"}}).
		AssertRedirect("/forgot-password").
		AssertProp("status", "Si ese correo tiene una cuenta, te mandamos un link para cambiar la contraseña.")
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)
}

func resetForm(t *testing.T, emails *mailtest.Fake) url.Values {
	t.Helper()
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	return url.Values{
		"token":                 {strings.TrimPrefix(link.Path, "/reset-password/")},
		"email":                 {link.Query().Get("email")},
		"password":              {"otra-clave-9"},
		"password_confirmation": {"otra-clave-9"},
	}
}
