package domains

import (
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type Conversation struct {
	Messages         []message.Message
	Session          *Session
	ActiveInvocation *Invocation
}
