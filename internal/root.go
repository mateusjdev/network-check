package internal

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "scruffy",
	Short: "A digital janitor with helpfull scripts",
	Run: func(cmd *cobra.Command, args []string) {
		config := InicializarConfiguracao()
		AddMessageListener(
			NewConsoleListener(InformationalLevel),
		)

		if config.TelegramBotToken != "" && config.TelegramChatID != 0 {
			tgListener, err := NewTelegramListener(
				WarningLevel,
				config.TelegramBotToken,
				config.TelegramChatID,
			)
			if err != nil {
				Error(err.Error())
			} else {
				AddMessageListener(tgListener)
			}
		}
		Info("Utilizando interface: " + config.Interface)
		novosIps := VerificarEnderecosIface(config.Interface)
		antigosIps := LerIps()
		if VerificarDiferencaIps(novosIps, antigosIps) {
			if err := SalvarIps(novosIps); err != nil {
				panic(err)
			}
		}

		VerificarConexaoIps(novosIps, config.DestinationDomainNames)
		ConferirDns(config.DnsList, novosIps)
	},
}

func init() {}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
