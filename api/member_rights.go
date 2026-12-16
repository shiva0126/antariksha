package api

import (
	"context"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

// Data rights beyond export and erasure: a nominee (DPDP Act s.14) and an
// email confirming that an account was deleted.

func (s *Server) memberRightsRoutes() {
	s.memberRoute("GET /api/me/nominee", s.memberNominee)
	s.memberRoute("PUT /api/me/nominee", s.saveMemberNominee)
	s.memberRoute("DELETE /api/me/nominee", s.deleteMemberNominee)
	s.memberRoute("GET /api/me/acknowledgements", s.memberAcknowledgements)
	s.memberRoute("PUT /api/me/acknowledgements", s.acknowledge)
}

// askAstriskNotice is the current version of the Ask Astrisk notice; a new
// version asks members to acknowledge again.
const askAstriskNotice = "ask-astrisk-v1"

func (s *Server) memberAcknowledgements(w http.ResponseWriter, r *http.Request, id string) {
	s.memberRows(w, r, `SELECT kind,version,acknowledged_at,(kind='ask_astrisk' AND version=$2) current FROM member_acknowledgements WHERE account_id=$1`, id, askAstriskNotice)
}

func (s *Server) acknowledge(w http.ResponseWriter, r *http.Request, id string) {
	var in struct{ Kind string }
	if !memberInput(w, r, &in) {
		return
	}
	if in.Kind != "ask_astrisk" {
		problem(w, 400, fmt.Errorf("unknown notice"))
		return
	}
	s.memberExec(w, r, `INSERT INTO member_acknowledgements(account_id,kind,version) VALUES($1,$2,$3) ON CONFLICT(account_id,kind,version) DO UPDATE SET acknowledged_at=member_acknowledgements.acknowledged_at`, id, in.Kind, askAstriskNotice)
}

func (s *Server) memberNominee(w http.ResponseWriter, r *http.Request, id string) {
	s.memberRows(w, r, `SELECT name,email,relation,updated_at FROM member_nominees WHERE account_id=$1`, id)
}

func (s *Server) saveMemberNominee(w http.ResponseWriter, r *http.Request, id string) {
	var in struct{ Name, Email, Relation string }
	if !memberInput(w, r, &in) {
		return
	}
	in.Name, in.Email, in.Relation = strings.TrimSpace(in.Name), strings.ToLower(strings.TrimSpace(in.Email)), strings.TrimSpace(in.Relation)
	if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email || in.Name == "" || len(in.Name) > 100 || len(in.Relation) > 60 {
		problem(w, 400, fmt.Errorf("enter the nominee's name and a valid email"))
		return
	}
	s.memberExec(w, r, `INSERT INTO member_nominees(account_id,name,email,relation) VALUES($1,$2,$3,$4) ON CONFLICT(account_id) DO UPDATE SET name=$2,email=$3,relation=$4,updated_at=now()`, id, in.Name, in.Email, in.Relation)
}

func (s *Server) deleteMemberNominee(w http.ResponseWriter, r *http.Request, id string) {
	s.memberExec(w, r, `DELETE FROM member_nominees WHERE account_id=$1`, id)
}

// confirmDeletion emails a verified address that the account is gone.
func (s *Server) confirmDeletion(email string) {
	if s.mailer == nil || email == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = s.mailer.Send(ctx, email, "Astrisk: your account has been deleted",
			"Your Astrisk account and the data stored with it (profile, charts, chats, matrimony profile, photos, messages and family groups you owned) were deleted on "+time.Now().Format("2 January 2006")+".\n\nRecords the law requires us to keep (the IP address an account was created from) are kept for one year and then erased.\n\nIf you did not ask for this, reply to this email.")
	}()
}
