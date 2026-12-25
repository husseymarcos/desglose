package mails

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
)

type WorkspaceInvitation struct {
	Inviter   string
	Workspace string
	Token     string
	Days      int
}

func (m WorkspaceInvitation) Build(context.Context) mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Sumate a %s en Desglose", m.Workspace),
		View:    "mails.workspace-invitation",
		Data:    m,
	}
}
