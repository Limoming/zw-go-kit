package xenv

import "os"

const (
	ProductionConstant  = "production"
	TestingConstant     = "testing"
	DevelopmentConstant = "development"
	LocalConstant       = "local"
)

var workdir string

func Env() string {
	v := os.Getenv("ENV")
	if len(v) == 0 {
		return LocalConstant
	}
	return v
}

func Production() bool {
	return Env() == ProductionConstant
}

func Testing() bool {
	return Env() == TestingConstant
}

func Development() bool {
	return Env() == DevelopmentConstant
}

func Local() bool {
	return Env() == LocalConstant
}

func LocalConfigPath() string {
	return os.Getenv("LOCAL_CONFIG_PATH")
}

func SetWorkdir(dir string) {
	workdir = dir
}

func Workdir() string {
	if len(workdir) > 0 {
		return workdir
	}
	pwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return pwd
}
