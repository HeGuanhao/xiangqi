//go:build !windows || !amd64

package update

import (
	"context"
	"net/http"
)

var updateProxy = http.ProxyFromEnvironment

const supported = false

func (engine) run(context.Context, report) error { return nil }
