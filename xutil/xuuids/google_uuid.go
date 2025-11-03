package xuuids

import (
	"github.com/google/uuid"
	"strconv"
	"strings"
)

// GetStrV4UUID V4版本获取唯一序列号
func GetStrV4UUID() (string, error) {
	uid, err := uuid.NewRandom()
	if err != nil {
		return "", err //nolint:wrapcheck
	}
	return strconv.FormatUint(uint64(uid.ID()), 10), nil
}

func GetUInt32V4UUID() (uint32, error) {
	uid, err := uuid.NewRandom()
	if err != nil {
		return 0, err //nolint:wrapcheck
	}
	return uid.ID(), nil
}

func GetUInt64V4UUID() (uint64, error) {
	uid, err := uuid.NewRandom()
	if err != nil {
		return 0, err //nolint:wrapcheck
	}
	return uint64(uid.ID()), nil
}

// GetCodeV4UUID V4版本获取唯一序列号
func GetCodeV4UUID() (string, error) {
	uid, err := uuid.NewRandom()
	if err != nil {
		return "", err //nolint:wrapcheck
	}
	return strings.Replace(uid.String(), "-", "", -1), nil
}
