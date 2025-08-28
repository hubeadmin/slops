package wire

import (
	"fmt"
	"github.com/adrg/xdg"
	"github.com/hubeadmin/slops/pkg/constants"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
	"os"
	"strings"
)

/*
ProvideConfig initializes and returns a new Koanf instance loaded with configuration
from a YAML file and overridden by environment variables.

The function follows a layered approach to configuration:

1. YAML Configuration File:
It first attempts to load a YAML configuration file. The path to this file is
determined in one of two ways, in order of precedence:
  - From the `SLOPS_CONFIG_PATH` environment variable, if set.
  - From the default location: `$XDG_CONFIG_HOME/SLOPS/config.yaml`.

If the configuration file cannot be loaded, an error is logged, and the function
returns nil.

2. Environment Variable Overrides:
After loading the file, the function loads environment variables that are prefixed
with "SLOPS_". These variables are merged into the existing configuration,
overriding any values that were set in the YAML file.

For example, the environment variable `SLOPS_DATABASE_HOST` will override the
configuration key `database.host`. Similarly, `SLOPS_TYPE` will override `type`.
*/
func ProvideConfig(log *zap.SugaredLogger) *koanf.Koanf {
	koanfConfig := koanf.New(".")

	var configPath string
	if configPath = os.Getenv(constants.ProjectConfigPathEnvKey); configPath == "" {
		configPath = fmt.Sprintf("%s/%s/config.yaml", xdg.ConfigHome, constants.ProjectName)
	}

	log.Infoln("using config", "path", configPath)

	err := koanfConfig.Load(file.Provider(configPath), yaml.Parser())
	if err != nil {
		log.Fatalln("error loading config", err)
	}
	// Environment variable override for SLOPS_* prefixed env vars
	err = koanfConfig.Load(env.Provider(constants.ProjectEnvPrefix, ".", func(s string) string {
		log.Debugln("override config variable", "env", s)

		return strings.ReplaceAll(strings.ToLower(
			strings.TrimPrefix(s, constants.ProjectEnvPrefix)), "_", ".")
	}), nil)
	if err != nil {
		log.Fatalln("error loading config", err)
	}

	return koanfConfig
}
