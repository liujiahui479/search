package main

import (
	"git.in.zhihu.com/ad-engine/tower/script/plutus/service-cli/cmd"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {

	log.Logger = log.Output(zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.DateTime,
	})

	if err := cmd.NewAdServerClientCommand().Execute(); err != nil {
		log.Fatal().Err(err).Msg("execute command")
	}
}
