package cmd

import (
	hcore "github.com/hiddify/hiddify-core/v2/hcore"
	"github.com/sagernet/sing-box/experimental/libbox"

	"github.com/spf13/cobra"
)

var hcommandRun = &cobra.Command{
	Use:   "run",
	Short: "run",
	Args:  cobra.OnlyValidArgs,
	RunE:  runCommand,
}

func init() {
	// hcommandRun.PersistentFlags().BoolP("help", "", false, "help for this command")
	// hcommandRun.Flags().StringVarP(&hiddifySettingPath, "hiddify", "d", "", "Hiddify Setting JSON Path")

	addHConfigFlags(hcommandRun)

	mainCommand.AddCommand(hcommandRun)
}

func runCommand(cmd *cobra.Command, args []string) error {
	if err := hcore.SetupStandalone("./tmp"); err != nil {
		return err
	}
	ctx := libbox.BaseContext(nil)
	return hcore.RunStandalone(ctx, hiddifySettingPath, configPath, defaultConfigs)
}
