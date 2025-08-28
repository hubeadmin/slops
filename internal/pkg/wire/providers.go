//nolint:unused // Source file for wire generation
package wire

import (
	"github.com/google/wire"
)

//nolint:gochecknoglobals // Intentional global declaration to facilitate wire generation, not to be used directly
var loggerSet = wire.NewSet(ProvideLogger)

//nolint:gochecknoglobals // Intentional global declaration to facilitate wire generation, not to be used directly
var configSet = wire.NewSet(ProvideConfig)

//nolint:gochecknoglobals // Intentional global declaration to facilitate wire generation, not to be used directly
var routerSet = wire.NewSet(ProvideRouterEngine)

//nolint:gochecknoglobals // Intentional global declaration to facilitate wire generation, not to be used directly
var httpSet = wire.NewSet(ProvideHTTPServer)

//nolint:gochecknoglobals // Intentional global declaration to facilitate wire generation, not to be used directly
var serverSet = wire.NewSet(ProvideServer)
