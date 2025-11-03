package v1

import (
	"github.com/infinitas-plus/zw-go-kit/xfs"
	"github.com/infinitas-plus/zw-go-kit/xutil"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

const (
	RootName       = "zw-go-project-layout"
	OldProjectName = "zw-go-project-layout"
	GitUrl         = "git@github.com:infinitas-plus/zw-go-project-layout.git"
	DeleteRoot     = "zw-go-project-layout"
)

type Option struct {
	ProjectName string
	Version     string
}

func Generate(option *Option) {
	err := generateV1(option)
	if err != nil {
		panic(err)
	}
}

func generateV1(o *Option) error {
	log.Info().Msg("[template] start generate server")
	log.Info().Msg("[template] start pull template from github")
	stdOut, stdErr, err := xutil.RunCommand("git", "clone", GitUrl)
	if err != nil {
		log.Error().Msgf("[template] git clone err %s", stdErr)
		return errors.WithStack(err)
	}
	log.Info().Msgf("[template] end pull template from github, rst is %s", stdOut)
	// replace productand springboot-skeleton
	customFs, err := xfs.InitAndReplace(RootName, OldProjectName, o.ProjectName)
	if err != nil {
		return errors.WithStack(err)
	}
	// 当前目录
	err = customFs.Create(".")
	if err != nil {
		return errors.WithStack(err)
	}
	stdOut, stdErr, err = xutil.RunCommand("rm", "-rf", DeleteRoot)
	if err != nil {
		log.Error().Msgf("[template] rm tmp files %s", stdErr)
		return errors.WithStack(err)
	}
	log.Info().Msgf("[template] rm tmp files success, rst is %s", stdOut)
	log.Info().Msg("[template] generate server success")
	return nil
}
