package xi18n

import (
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
	"testing"
)

func Test_ValidateLang(t *testing.T) {
	i18nResource := NewI18nResource("", "xxx")
	err := i18nResource.ValidateLang(language.English, 1, 1, "")
	assert.NotNil(t, err)
	err = i18nResource.ValidateLang(language.SimplifiedChinese, 1, 1, "")
	assert.NotNil(t, err)
	err = i18nResource.ValidateLang(language.SimplifiedChinese, 1, 5, "")
	assert.Nil(t, err)

	err = i18nResource.Validate(NewResourceValidate().
		Add(language.English, 0, 100, "").
		Add(language.SimplifiedChinese, 1, 100, ""))
	assert.Nil(t, err)
}
