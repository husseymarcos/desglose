package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// team is a workspace with one admin and one agent.
type team struct {
	workspace    models.Workspace
	admin, agent models.User
	path         string
}

func newTeam(client *laraveltest.Client) team {
	w := client.Create(factories.Workspace)
	tm := team{workspace: w, admin: client.Create(factories.User), agent: client.Create(factories.User), path: fmt.Sprintf("/w/%d", w.ID)}
	join(client, w, tm.admin, models.RoleAdmin)
	join(client, w, tm.agent, models.RoleAgent)
	return tm
}

func join(client *laraveltest.Client, w models.Workspace, user models.User, role models.Role) {
	err := model.Create(client.Context(), &models.WorkspaceMember{WorkspaceID: w.ID, UserID: user.ID, Role: role, Active: true})
	if err != nil {
		panic(err)
	}
}

func memberOf(t *testing.T, ctx context.Context, w models.Workspace, user models.User) models.WorkspaceMember {
	t.Helper()
	m, err := model.Query[models.WorkspaceMember]().WhereEq("workspace_id", w.ID).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func reload(t *testing.T, ctx context.Context, w models.Workspace) models.Workspace {
	t.Helper()
	w, err := model.Find[models.Workspace](ctx, w.ID)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func settingsForm() url.Values {
	return url.Values{
		"name": {" Red Norte "}, "brand_color": {"#FFE600"}, "whatsapp": {"011 5555-0142"},
		"validity_days": {"30"}, "reference_rate": {"36,5"},
	}
}

func invite(email, role string) url.Values {
	return url.Values{"email": {email}, "role": {role}}
}

func tokens(emails *mailtest.Fake) []string {
	var found []string
	for _, sent := range emails.Queued[mails.WorkspaceInvitation]() {
		found = append(found, sent.Mailable.Token)
	}
	return found
}

func newAccount() url.Values {
	return url.Values{"name": {"Leo Paz"}, "password": {"secreto123"}, "password_confirmation": {"secreto123"}}
}

func TestSigningUpCreatesAWorkspaceWithItsAdmin(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signUpForm())
	client.Get("/w/1").AssertOK().AssertInertia("Dashboard").
		AssertProp("workspace.name", "Red Sur").
		AssertProp("workspace.color", "#0a4dff").
		AssertProp("is_admin", true)
	if w := reload(t, client.Context(), models.Workspace{ID: 1}); w.ValidityDays != 15 {
		t.Errorf("validity = %d, want 15", w.ValidityDays)
	}
}

func TestAdminsEditTheSettings(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	client = client.ActingAs(&tm.admin)
	client.Post(tm.path+"/settings", settingsForm()).AssertRedirect(tm.path + "/settings")

	w := reload(t, client.Context(), tm.workspace)
	if w.Name != "Red Norte" || w.BrandColor != "#ffe600" || *w.Whatsapp != "5491155550142" || w.ValidityDays != 30 || *w.ReferenceRateBps != 3650 {
		t.Errorf("saved %+v", w)
	}
	client.Get(tm.path+"/settings").AssertOK().AssertInertia("Settings").
		AssertProp("whatsapp", "+54 9 11 5555 0142").
		AssertProp("reference_rate", "36,50").
		AssertProp("workspace.text_color", "#000000")

	form := settingsForm()
	form.Set("whatsapp", "")
	form.Set("reference_rate", "")
	client.Post(tm.path+"/settings", form).AssertRedirect(tm.path + "/settings")
	if w := reload(t, client.Context(), tm.workspace); w.Whatsapp != nil || w.ReferenceRateBps != nil {
		t.Errorf("optional settings were not cleared: %+v", w)
	}
}

func TestSettingsAreValidated(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	client = client.ActingAs(&tm.admin)
	for field, bad := range map[string][]string{
		"name":           {"", strings.Repeat("a", 81)},
		"brand_color":    {"", "azul", "#fff", "#0a4dff;x"},
		"whatsapp":       {"cinco", "123"},
		"validity_days":  {"", "0", "366"},
		"reference_rate": {"-1", "200,01", "3,555"},
	} {
		for _, value := range bad {
			form := settingsForm()
			form.Set(field, value)
			client.Post(tm.path+"/settings", form).AssertInvalid(field)
		}
	}
	if w := reload(t, client.Context(), tm.workspace); w.Name != tm.workspace.Name {
		t.Error("an invalid form was saved")
	}
}

func TestLogo(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	tm := newTeam(client)
	client = client.ActingAs(&tm.admin)
	path := tm.path + "/settings"

	client.Upload(path, settingsForm(), webtest.FakeImage("logo", "logo.png", 900, 300)).AssertRedirect(tm.path + "/settings")
	first := *reload(t, client.Context(), tm.workspace).LogoPath
	client.Disk("public").AssertExists(first)

	svg := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`
	for name, file := range map[string]webtest.File{
		"svg":         {Field: "logo", Name: "logo.svg", Content: []byte(svg)},
		"svg renamed": {Field: "logo", Name: "logo.png", Content: []byte(svg)},
		"broken png":  {Field: "logo", Name: "logo.png", Content: []byte("\x89PNG\r\n\x1a\n nada")},
		"too big":     webtest.FakeFile("logo", "logo.png", 2049),
	} {
		t.Run(name, func(*testing.T) { client.Upload(path, settingsForm(), file).AssertInvalid("logo") })
	}

	client.Post(path, settingsForm())
	if got := reload(t, client.Context(), tm.workspace).LogoPath; got == nil || *got != first {
		t.Error("saving without a file changed the logo")
	}
	client.Upload(path, settingsForm(), webtest.FakeImage("logo", "logo.png", 10, 10))
	client.Delete(path + "/logo").AssertRedirect(tm.path + "/settings")
	if reload(t, client.Context(), tm.workspace).LogoPath != nil {
		t.Error("the logo is still set")
	}
	// Shared proposals will keep pointing at the logo they were sent with.
	client.Disk("public").AssertExists(first)
}

func TestInvitationCreatesAnAccountOnce(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	tm := newTeam(client)
	client.ActingAs(&tm.admin).Post(tm.path+"/invitations", invite("Leo@Example.com", "agent")).AssertRedirect(tm.path + "/members")
	emails.AssertQueued(func(_ mails.WorkspaceInvitation, email mail.QueuedEmail) bool {
		return email.HasTo("leo@example.com") && strings.Contains(email.Subject, tm.workspace.Name) &&
			strings.Contains(email.HTML, "/invitations/"+tokens(emails)[0])
	})

	link := "/invitations/" + tokens(emails)[0]
	client.Get(link).AssertOK().AssertInertia("Invitation").AssertProp("step", "register").AssertProp("email", "leo@example.com")
	client.Post(link, url.Values{"name": {""}}).AssertInvalid("name", "password")
	client.Get(link).AssertOK()

	form := newAccount()
	form.Set("email", "otro@example.com")
	form.Set("role", "admin")
	client.Post(link, form).AssertRedirect(tm.path + "/profile").AssertAuthenticated()
	leo, err := model.Query[models.User]().WhereEq("email", "leo@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if m := memberOf(t, client.Context(), tm.workspace, leo); m.Role != models.RoleAgent || !m.Active {
		t.Errorf("member = %+v", m)
	}

	client.Get(link).AssertNotFound().AssertInertia("InvitationGone")
	client.Post(link, nil).AssertNotFound()
}

func TestInvitationsExpireAndCanBeReplacedOrRevoked(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	tm := newTeam(client)
	admin := client.ActingAs(&tm.admin)
	admin.Post(tm.path+"/invitations", invite("leo@example.com", "agent"))
	admin.Post(tm.path+"/invitations", invite("leo@example.com", "admin"))
	admin.Post(tm.path+"/invitations", invite("ana@example.com", "agent"))
	links := tokens(emails)
	admin.Get(tm.path+"/members").AssertOK().AssertPropCount("invitations", 2)

	client.Get("/invitations/" + links[0]).AssertNotFound()
	client.Get("/invitations/"+links[1]).AssertOK().AssertProp("role", "admin")
	admin.Delete(tm.path + "/invitations/2").AssertRedirect(tm.path + "/members")
	client.Get("/invitations/" + links[1]).AssertNotFound()

	client.Travel(7*24*time.Hour + time.Minute)
	client.Get("/invitations/" + links[2]).AssertNotFound()
	client.Post("/invitations/"+links[2], newAccount()).AssertNotFound()
}

func TestInvitationForAnExistingAccount(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	tm := newTeam(client)
	client.Post("/register", signUpForm())
	client.Post("/logout", nil)
	client.ActingAs(&tm.admin).Post(tm.path+"/invitations", invite("carla@example.com", "agent"))
	link := "/invitations/" + tokens(emails)[0]

	client.ActingAs(&tm.agent).Get(link).AssertProp("step", "wrong_account")
	client.ActingAs(&tm.agent).Post(link, nil).AssertRedirect(link)

	// Without logging in, the link must not open or change that account.
	client.Get(link).AssertProp("step", "login")
	client.Post(link, newAccount()).AssertRedirect(link + "/login").AssertGuest()
	client.Get(link + "/login").AssertRedirect("/login")
	client.Post("/login", loginForm("carla@example.com", "secreto123")).AssertRedirect(link + "/login")
	client.Get(link).AssertProp("step", "accept")
	client.Post(link, nil).AssertRedirect(tm.path + "/profile")

	client.Get("/dashboard").AssertOK().AssertInertia("Workspaces").AssertPropCount("workspaces", 2)
}

func TestMembersCannotBeInvitedAgain(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	tm := newTeam(client)
	client = client.ActingAs(&tm.admin)
	client.Post(tm.path+"/invitations", invite(tm.agent.Email, "agent")).AssertInvalidMessage("email", "ya está en tu red")
	client.Patch(fmt.Sprintf("%s/members/%d", tm.path, memberOf(t, client.Context(), tm.workspace, tm.agent).ID), url.Values{"active": {"0"}})
	client.Post(tm.path+"/invitations", invite(tm.agent.Email, "agent")).AssertInvalidMessage("email", "desactivada")
	client.Post(tm.path+"/invitations", invite("leo@example.com", "owner")).AssertInvalid("role")
	emails.AssertQueuedTimes[mails.WorkspaceInvitation](0)
}

func TestDeactivatedAgentsLoseAccessAndStayOnRecord(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	path := fmt.Sprintf("%s/members/%d", tm.path, memberOf(t, client.Context(), tm.workspace, tm.agent).ID)

	agent := client.ActingAs(&tm.agent)
	agent.Get(tm.path).AssertOK()
	client.ActingAs(&tm.admin).Patch(path, url.Values{"active": {"0"}}).AssertRedirect(tm.path + "/members")
	agent.Get(tm.path).AssertNotFound()
	agent.Post(tm.path+"/profile", url.Values{"whatsapp": {"11 5555 0142"}}).AssertNotFound()
	agent.Get("/dashboard").AssertOK().AssertPropCount("workspaces", 0)
	if memberOf(t, client.Context(), tm.workspace, tm.agent).Active {
		t.Error("still active")
	}

	client.ActingAs(&tm.admin).Patch(path, url.Values{"active": {"1"}})
	agent.Get(tm.path).AssertOK()
}

func TestTheLastAdminCannotBeDeactivated(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	own := fmt.Sprintf("%s/members/%d", tm.path, memberOf(t, client.Context(), tm.workspace, tm.admin).ID)
	client.ActingAs(&tm.admin).Patch(own, url.Values{"active": {"0"}}).AssertInvalidMessage("active", "Siempre tiene que quedar un admin")
	client.ActingAs(&tm.admin).Get(tm.path).AssertOK()

	// Another admin may do it, and then they are the last one.
	other := client.Create(factories.User)
	join(client, tm.workspace, other, models.RoleAdmin)
	client.ActingAs(&other).Patch(own, url.Values{"active": {"0"}}).AssertRedirect(tm.path + "/members")
	client.ActingAs(&tm.admin).Get(tm.path + "/members").AssertNotFound()
}

func TestAgentsSetTheirWhatsapp(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	client = client.ActingAs(&tm.agent)
	client.Post(tm.path+"/profile", url.Values{"whatsapp": {"15"}}).AssertInvalid("whatsapp")
	client.Post(tm.path+"/profile", url.Values{"whatsapp": {"(0221) 555-1234"}}).AssertRedirect(tm.path + "/profile")
	if got := memberOf(t, client.Context(), tm.workspace, tm.agent).Whatsapp; got == nil || *got != "5492215551234" {
		t.Errorf("whatsapp = %v", got)
	}
	client.Get(tm.path+"/profile").AssertProp("whatsapp", "+54 9 221 555 1234")
	if memberOf(t, client.Context(), tm.workspace, tm.admin).Whatsapp != nil {
		t.Error("another member's number changed")
	}
}

// TestOnlyTheRightPeopleGetIn sends every workspace request as someone who must
// not get in. Agents are refused what is for admins, and outsiders everything.
func TestOnlyTheRightPeopleGetIn(t *testing.T) {
	client := tests.New(t)
	mailtest.New(client)
	tm, other := newTeam(client), newTeam(client)
	client.ActingAs(&tm.admin).Post(tm.path+"/invitations", invite("leo@example.com", "agent"))
	agentID := memberOf(t, client.Context(), tm.workspace, tm.agent).ID

	type request struct {
		method, path string
		form         url.Values
		adminOnly    bool
	}
	requests := func(base string) []request {
		return []request{
			{"GET", base, nil, false},
			{"GET", base + "/profile", nil, false},
			{"POST", base + "/profile", url.Values{"whatsapp": {"11 5555 0142"}}, false},
			{"GET", base + "/settings", nil, true},
			{"POST", base + "/settings", settingsForm(), true},
			{"DELETE", base + "/settings/logo", nil, true},
			{"GET", base + "/members", nil, true},
			{"PATCH", fmt.Sprintf("%s/members/%d", base, agentID), url.Values{"active": {"0"}}, true},
			{"POST", base + "/invitations", invite("ana@example.com", "admin"), true},
			{"DELETE", base + "/invitations/1", nil, true},
		}
	}
	send := func(client *laraveltest.Client, req request) *webtest.Response {
		switch req.method {
		case "POST":
			return client.Post(req.path, req.form)
		case "PATCH":
			return client.Patch(req.path, req.form)
		case "DELETE":
			return client.Delete(req.path)
		default:
			return client.Get(req.path)
		}
	}

	outsider := client.ActingAs(&other.admin)
	for _, req := range requests(tm.path) {
		send(outsider, req).AssertNotFound()
	}
	// IDs of another workspace, through a workspace of their own.
	outsider.Patch(fmt.Sprintf("%s/members/%d", other.path, agentID), url.Values{"active": {"0"}}).AssertNotFound()
	outsider.Delete(other.path + "/invitations/1").AssertNotFound()

	for _, req := range requests(tm.path) {
		if req.adminOnly {
			send(client.ActingAs(&tm.agent), req).AssertForbidden()
		}
	}

	if w := reload(t, client.Context(), tm.workspace); w.Name != tm.workspace.Name {
		t.Error("the settings changed")
	}
	if !memberOf(t, client.Context(), tm.workspace, tm.agent).Active {
		t.Error("the agent was deactivated")
	}
	client.ActingAs(&tm.admin).Get(tm.path+"/members").AssertPropCount("invitations", 1).AssertPropCount("members", 2)

	for _, req := range requests(tm.path) {
		send(client, req).AssertRedirect("/login")
	}
}
