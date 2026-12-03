package gladecli

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"os"

	"github.com/glade-sh/glade/internal/server"
)

type listenerOwner struct {
	options server.AuthorityOptions
	file    string
}

type listenerCredential struct {
	Origin     string                `json:"origin"`
	Capability string                `json:"capability"`
	Management *orgManagementAddress `json:"orgManagement,omitempty"`
}

func newListenerOwner(address string, publicDemo bool) (listenerOwner, error) {
	owner := listenerOwner{options: server.AuthorityOptions{AllowPublicDemo: publicDemo}}
	if publicDemo {
		return owner, nil
	}
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return listenerOwner{}, fmt.Errorf("generate local listener credential: %w", err)
	}
	owner.options.OwnerCapability = base64.RawURLEncoding.EncodeToString(random[:])
	bound, err := netip.ParseAddrPort(address)
	if err != nil || !bound.Addr().IsLoopback() {
		// A network listener uses an explicitly configured header credential or
		// an issued token. Never advertise a browser credential for plain HTTP
		// on a non-loopback address.
		return owner, nil
	}
	dir, err := privateListenerDirectory(true)
	if err != nil {
		return listenerOwner{}, fmt.Errorf("secure local listener credentials: %w", err)
	}
	file, err := os.CreateTemp(dir, "listener-*.json")
	if err != nil {
		return listenerOwner{}, err
	}
	owner.file = file.Name()
	credential := listenerCredential{Origin: server.URL(bound.String()), Capability: owner.options.OwnerCapability}
	writeErr := json.NewEncoder(file).Encode(credential)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		owner.close()
		if writeErr != nil {
			return listenerOwner{}, writeErr
		}
		return listenerOwner{}, closeErr
	}
	return owner, nil
}

func (o listenerOwner) print(w io.Writer) {
	if o.file != "" {
		fmt.Fprintf(w, "Owner credentials  %s\n", o.file)
	}
}

func (o listenerOwner) close() {
	if o.file != "" {
		_ = os.Remove(o.file)
	}
}
