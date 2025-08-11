package agent

import (
	"fmt"

	cobraconfig "github.com/pastdev/configloader/pkg/cobra"
	"github.com/pastdev/gbw/pkg/agent"
	"github.com/spf13/cobra"
)

func runCmd(cfgldr *cobraconfig.ConfigLoader[map[any]any]) *cobra.Command {
	cmd := cobra.Command{
		Use:    "run",
		Short:  `Run the agent in the foreground.`,
		Hidden: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := cfgldr.Config()
			if err != nil {
				return fmt.Errorf("get config: %w", err)
			}

			err = agent.New().Start()
			if err != nil {
				return fmt.Errorf("agent start: %w", err)
			}
			return nil
		},
	}

	return &cmd
}

func startCmd(cfgldr *cobraconfig.ConfigLoader[map[any]any]) *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: `Start the agent in the background.`,
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := cfgldr.Config()
			if err != nil {
				return fmt.Errorf("get config: %w", err)
			}

			return bgstart()
		},
	}
}

func stopCmd(cfgldr *cobraconfig.ConfigLoader[map[any]any]) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: `Stop the agent.`,
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := cfgldr.Config()
			if err != nil {
				return fmt.Errorf("get config: %w", err)
			}

			err = agent.New().Stop()
			if err != nil {
				return fmt.Errorf("agent stop: %w", err)
			}
			return nil
		},
	}
}

func New(cfgldr *cobraconfig.ConfigLoader[map[any]any]) *cobra.Command {
	cmd := cobra.Command{
		Use:   "agent",
		Short: `Manage the gbw agent.`,
	}

	cmd.AddCommand(runCmd(cfgldr))
	cmd.AddCommand(startCmd(cfgldr))
	cmd.AddCommand(stopCmd(cfgldr))

	return &cmd
}
