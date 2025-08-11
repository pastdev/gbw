package root

import (
	"encoding/json"
	"fmt"
	"io"

	cobraconfig "github.com/pastdev/configloader/pkg/cobra"
	"github.com/pastdev/configloader/pkg/config"
	cfgldrlog "github.com/pastdev/configloader/pkg/log"
	"github.com/pastdev/gbw/cmd/gbw/agent"
	"github.com/pastdev/gbw/pkg/log"
	"github.com/spf13/cobra"
)

func New() *cobra.Command {
	cfgldr := cobraconfig.ConfigLoader[map[any]any]{
		DefaultSources: config.Sources[map[any]any]{
			config.DirSource[map[any]any]{Path: "~/.config/gbw.d"},
		},
	}
	var logLevel string
	var logFormat string

	cmd := cobra.Command{
		Use:   "gbw",
		Short: `A CLI client for bitwarden.`,
		PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
			cfgldrlog.Logger = log.Logger
			return nil
		},
	}

	cfgldr.PersistentFlags(&cmd).FileSourceVar(
		config.YamlUnmarshal[map[any]any](),
		"config",
		"location of one or more config files")
	cfgldr.PersistentFlags(&cmd).DirSourceVar(
		config.YamlUnmarshal[map[any]any](),
		"config-dir",
		"location of one or more config directories")
	cmd.PersistentFlags().StringVar(&logLevel, "log", "info", "log level")
	cmd.PersistentFlags().StringVar(&logFormat, "log-format", "pretty", "log format (pretty|json)")

	cfgldr.AddSubCommandTo(
		&cmd,
		cobraconfig.WithConfigCommandOutput(
			"json",
			func(w io.Writer, cfg *map[any]any) error {
				jsonmap := map[string]any{}
				for k, v := range *cfg {
					jsonmap[fmt.Sprintf("%s", k)] = v
				}

				err := json.NewEncoder(w).Encode(jsonmap)
				if err != nil {
					return fmt.Errorf("format json: %w", err)
				}
				return nil
			},
		),
		cobraconfig.WithConfigCommandSilenceUsage[map[any]any](true))

	cmd.AddCommand(agent.New(&cfgldr))

	return &cmd
}
