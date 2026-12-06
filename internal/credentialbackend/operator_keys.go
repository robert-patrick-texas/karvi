package credentialbackend

import (
	"github.com/robert-patrick-texas/karvi/credentials"
	"github.com/robert-patrick-texas/karvi/internal/configload"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/credfile"
	"github.com/robert-patrick-texas/karvi/internal/credentialbackend/operatorkeys"
)

// OperatorKeyRules are the file rules planning judges ssh.identities under
// (operatorkeys.Judge): the operator's user-scope credential file rules.
func OperatorKeyRules(cfg configload.Snapshot, operator credentials.Operator) credfile.Rules {
	return fileRules(cfg, operator, operatorkeys.Backend, "user", false)
}
