package pppoe

import (
	"crypto/hmac"
	"crypto/md5"
)

// Ways a client of the server can prove who it is.
const (
	PAP    = "pap"
	CHAP   = "chap"
	MSCHAP = "mschap2"
)

// Attempt is what a client sent. With PAP it is the password itself; with the
// others an answer to a challenge of the server.
type Attempt struct {
	User      string `json:"user"`
	Method    string `json:"method"`
	Password  string `json:"password,omitempty"`
	ID        byte   `json:"id,omitempty"`
	Challenge []byte `json:"challenge,omitempty"` // the server's
	Peer      []byte `json:"peer,omitempty"`      // the client's, with MS-CHAPv2
	Response  []byte `json:"response,omitempty"`
}

// Verdict is the answer to an attempt.
type Verdict struct {
	OK    bool   `json:"ok"`
	Proof string `json:"proof,omitempty"` // of MS-CHAPv2, for the client
	Why   string `json:"why,omitempty"`   // for the log, never for the client
}

// Verify judges an answer to a challenge when the password is known here.
func Verify(a Attempt, password string) Verdict {
	switch a.Method {
	case CHAP:
		h := md5.Sum(append(append([]byte{a.ID}, password...), a.Challenge...))
		return Verdict{OK: hmac.Equal(h[:], a.Response)}
	case MSCHAP:
		if len(a.Challenge) != 16 || len(a.Peer) != 16 || len(a.Response) != 24 {
			return Verdict{}
		}
		if !hmac.Equal(ntResponse(a.Challenge, a.Peer, a.User, password), a.Response) {
			return Verdict{}
		}
		return Verdict{OK: true, Proof: msSuccess(a.Challenge, a.Peer, a.Response, a.User, password)}
	}
	return Verdict{}
}
