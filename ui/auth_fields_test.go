package ui

import (
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"testing"
)

func TestAuthenticationInputVisibility(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	for _, creator := range []bool{false, true} {
		u := &application{templateMode: creator}
		u.taskPage()
		assertPassword := func() {
			t.Helper()
			form, ok := u.authFields.Objects[0].(*widget.Form)
			if !ok || len(form.Items) != 1 || form.Items[0].Widget != u.password || u.useKey {
				t.Fatal("password mode does not show password entry")
			}
		}
		assertPassword()
		u.authSelection.SetSelected("私钥认证")
		form := u.authFields.Objects[0].(*widget.Form)
		if len(form.Items) != 2 || !u.useKey {
			t.Fatal("key inputs missing")
		}
		u.authSelection.SetSelected("密码认证")
		assertPassword()
		u.authTabs.SelectIndex(1)
		if !u.useKey {
			t.Fatal("template key selection not synchronized")
		}
		u.authenticationFields()
		if !u.useKey {
			t.Fatal("rebuilding auth fields loses selected auth")
		}
		_ = container.NewStack(u.authFields)
	}
}
