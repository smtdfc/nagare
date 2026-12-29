package domains

import (
	"github.com/nagare-agent/nagare/pkgs/message"
)

type Conversation struct {
	Messages         []message.Message
	Session          *Session
	ActiveInvocation *Invocation
}
