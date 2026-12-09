package rootcmd

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"time"

	"go.uber.org/zap"

	"github.com/loginovm/binary-release-prototype/internal/platform/cmdtool"
	devpenv "github.com/loginovm/binary-release-prototype/internal/platform/env"
	"github.com/loginovm/binary-release-prototype/internal/platform/fs"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/credsmanager"
	datachecker "github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/data_checker"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/downloader"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/usecase"
	"github.com/loginovm/binary-release-prototype/internal/platform/rootcmd/update/versioninfo"
	"github.com/loginovm/binary-release-prototype/internal/platform/zapctx"
)

const envNoCheckUpdate = "MWS_CLI_NO_CHECK_UPDATE"

type CheckUpdateActionConfig struct {
	NoColor bool
	Silent  bool
}

func CheckUpdateAction(getConfig func() CheckUpdateActionConfig) cmdtool.Action {
	var noCheckUpdate bool

	return cmdtool.Action{
		BindFlags: func(fs cmdtool.FlagSet) {
			fs.BoolVar(&noCheckUpdate, "no-check-update", false, "Do not check for updated cli. Flag can be set via 'MWS_CLI_NO_CHECK_UPDATE' env")
		},
		OnDone: func(ctx context.Context, _ []string, err error) error {
			if err != nil {
				return err
			}

			if cmdtool.CMDMetadata(ctx).Name() == updateCommandName {
				return nil
			}

			cfg := getConfig()
			env := devpenv.RealEnv{}
			if DownloadURL == "" || cfg.Silent || noCheckUpdate || parseBoolEnv(ctx, env, envNoCheckUpdate) {
				return nil
			}

			fileSystem := fs.NewRecommendedReal()
			checker := usecase.NewUpdateChecker(
				downloader.NewHTTPDownloader(http.Client{Timeout: httpTimeout}, DownloadURL),
				versioninfo.NewVersionInfo(Version),
				credsmanager.NewFileCredentialManager(fileSystem, os.Stdin, os.Stdout),
				datachecker.NewDataChecker(fileSystem, env, AppName, time.Now()),
				cmdtool.ErrOutput(ctx),
				AppName,
				requireUserCredentials(),
				cfg.NoColor,
				UpdateNotice,
			)
			if err = checker.Check(ctx); err != nil {
				zapctx.Warn(ctx, "check update", zap.Error(err))
			}

			return nil
		},
	}
}

func parseBoolEnv(ctx context.Context, env devpenv.Env, key string) bool {
	envValue := env.Getenv(key)
	if envValue == "" {
		return false
	}

	value, err := strconv.ParseBool(envValue)
	if err != nil {
		zapctx.Warn(ctx, "parse bool env", zap.String("key", key), zap.Error(err))
		return false
	}
	return value
}
