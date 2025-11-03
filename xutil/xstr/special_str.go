package xstr

import (
	mapset "github.com/deckarep/golang-set/v2"
	"regexp"
	"unicode"
)

var testRegexp = regexp.MustCompile(`[\x{e6a1}\x{e05e}\x{200b}\x{200d}\x{2003}\x{200e}\x{200f}\x{2063}\x{00ad}\x{0000}-\x{0009}\x{001A}-\x{001B}\x{001C}-\x{001F}\x{0080}-\x{008F}\x{0090}-\x{009F}\x{00A0}\x{0242}-\x{024F}\x{0370}-\x{0373}\x{0376}-\x{0379}\x{037B}-\x{037D}\x{037F}\x{0380}-\x{0383}\x{038B}\x{038D}\x{03A2}\x{0487}\x{04CF}\x{04FA}-\x{04FF}\x{0510}-\x{051F}\x{0520}-\x{052F}\x{0530}\x{0557}-\x{0558}\x{0560}\x{0588}\x{058B}-\x{058F}\x{05C8}-\x{05CF}\x{05EB}-\x{05EF}\x{05F5}-\x{05FF}\x{0600}-\x{060A}\x{0616}-\x{061A}\x{061C}-\x{061D}\x{0620}\x{063B}-\x{063F}\x{070E}-\x{070F}\x{074B}-\x{074C}\x{076E}-\x{076F}\x{0770}-\x{077F}\x{07B2}-\x{07BF}\x{07C0}-\x{07FF}\x{0800}-\x{08FF}\x{0900}\x{093A}-\x{093B}\x{094E}-\x{094F}\x{0955}-\x{0957}\x{0971}-\x{097C}\x{097E}-\x{097F}\x{0980}\x{0984}\x{098D}-\x{098E}\x{0991}-\x{0992}\x{09A9}\x{09B1}\x{09B3}-\x{09B5}\x{09BA}-\x{09BB}\x{09C5}-\x{09C6}\x{09C9}-\x{09CA}\x{09CF}\x{09D0}-\x{09D6}\x{09D8}-\x{09DB}\x{09DE}\x{09E4}-\x{09E5}\x{09FB}-\x{09FF}\x{0A00}\x{0A04}\x{0A0B}-\x{0A0E}\x{0A11}-\x{0A12}\x{0A29}\x{0A31}\x{0A34}\x{0A3A}-\x{0A3B}\x{0A3D}\x{0A43}-\x{0A46}\x{0A49}-\x{0A4A}\x{0A4E}-\x{0A4F}\x{0A50}-\x{0A58}\x{0A5D}\x{0A5F}\x{0A60}-\x{0A65}\x{0A70}-\x{0A7F}\x{0A80}\x{0A84}\x{0A8E}\x{0A92}\x{0AA9}\x{0AB1}\x{0AB4}\x{0ABA}-\x{0ABB}\x{0AC6}\x{0ACA}\x{0ACE}-\x{0ACF}\x{0AD1}-\x{0ADF}\x{0AE4}-\x{0AE5}\x{0AF0}\x{0AF2}-\x{0AFF}\x{0B00}\x{0B04}\x{0B0D}-\x{0B0E}\x{0B11}-\x{0B12}\x{0B29}\x{0B31}\x{0B34}\x{0B3A}-\x{0B3C}\x{0B44}-\x{0B46}\x{0B49}-\x{0B4A}\x{0B4E}-\x{0B4F}\x{0B50}-\x{0B55}\x{0B58}-\x{0B5B}\x{0B5E}\x{0B62}-\x{0B65}\x{0B72}-\x{0B7F}\x{0B80}-\x{0B81}\x{0B84}\x{0B8B}-\x{0B8D}\x{0B91}\x{0B96}-\x{0B98}\x{0B9B}\x{0B9D}\x{0BA0}-\x{0BA2}\x{0BA5}-\x{0BA7}\x{0BAB}-\x{0BAD}\x{0BBA}-\x{0BBD}\x{0BC3}-\x{0BC5}\x{0BC9}\x{0BCE}-\x{0BCF}\x{0BD0}-\x{0BD6}\x{0BD8}-\x{0BDF}\x{0BE0}-\x{0BE5}\x{0BFB}-\x{0BFF}\x{0C00}\x{0C04}\x{0C0D}\x{0C11}\x{0C29}\x{0C34}\x{0C3A}-\x{0C3D}\x{0C45}\x{0C49}\x{0C50}-\x{0C54}\x{0C57}-\x{0C5F}\x{0C62}-\x{0C65}\x{0C70}-\x{0C7F}\x{0C80}-\x{0C81}\x{0C84}\x{0C8D}\x{0C91}\x{0CA9}\x{0CB4}\x{0CBA}-\x{0CBB}\x{0CC5}\x{0CC9}\x{0CCE}-\x{0CCF}\x{0CD0}-\x{0CD4}\x{0CD7}-\x{0CDD}\x{0CDF}\x{0CE2}-\x{0CE5}\x{0CF0}-\x{0CFF}\x{0D00}-\x{0D01}\x{0D04}\x{0D0D}\x{0D11}\x{0D29}\x{0D2A}-\x{0D2D}\x{0D3A}-\x{0D3D}\x{0D44}-\x{0D45}\x{0D49}\x{0D4E}-\x{0D4F}\x{0D50}-\x{0D56}\x{0D58}-\x{0D5F}\x{0D62}-\x{0D65}\x{0D70}-\x{0D7F}\x{0D80}-\x{0D81}\x{0D84}\x{0D97}-\x{0D99}\x{0DB2}\x{0DBC}\x{0DBE}-\x{0DBF}\x{0DC7}-\x{0DC9}\x{0DCB}-\x{0DCE}\x{0DD5}\x{0DD7}\x{0DE0}-\x{0DEF}\x{0DF0}-\x{0DF1}\x{0DF5}-\x{0DFF}\x{0E00}\x{0E3D}-\x{0E3E}\x{0E5C}-\x{0E5F}\x{0E60}-\x{0E7F}\x{0E80}\x{0E83}\x{0E85}\x{0E89}\x{0E8B}-\x{0E8C}\x{0E8E}-\x{0E8F}\x{0E90}-\x{0E93}\x{0E98}\x{0EA0}\x{0EA4}\x{0EA6}\x{0EA8}-\x{0EA9}\x{0EAC}\x{0EBA}\x{0EBE}-\x{0EBF}\x{0EC5}\x{0EC7}\x{0ECE}-\x{0ECF}\x{0EDA}-\x{0EDB}\x{0EE0}-\x{0EFF}\x{0F48}\x{0F6B}-\x{0F6F}\x{0F70}\x{0F8C}\x{0F98}\x{0FBD}\x{0FCD}-\x{0FCE}\x{0FD2}-\x{0FDF}\x{0FE0}-\x{0FFF}\t\n\r\f]`)

// \p{P} 标点符号
// \p{N} 数字
// \p{M} 标记
// \p{S} 符号
// \s 空白符
var testRegexp2 = regexp.MustCompile(`[\p{P}\p{N}\p{M}\p{S}\s]`)

// var specialSpaceRune = mapset.NewSet[string]("\\x{2006}", "\\x{2060}", "\\x{feff}", "\\x{3000}", "\\x{2000}", "\\x{202f}", "\\x{2002}")
var specialSpaceRune = mapset.NewSet[rune](8198, 8288, 65279, 12288, 8192, 8239, 8194)

type specialNormalType = string

const (
	specialNormalTypeOk       specialNormalType = "Ok"
	specialNormalTypeNo       specialNormalType = "No"
	specialNormalTypeNotMatch specialNormalType = "NotMatch"
	specialNormalTypeSpace    specialNormalType = "Space"
)

func SpecialInvisibleSearch(str string) bool {
	return testRegexp.MatchString(str)
}
func SpecialInvisibleClear(str string) string {
	return testRegexp.ReplaceAllString(str, "")
}

// func SpecialAbnormalSpaceReplace(str string) string {
// 	return testRegexp3.ReplaceAllString(str, " ")
// }

func specialNormal(text rune) specialNormalType {
	if unicode.IsLetter(text) {
		return specialNormalTypeOk
	}
	if unicode.Is(unicode.Han, text) {
		return specialNormalTypeNo
	}
	if testRegexp2.MatchString(string(text)) {
		return specialNormalTypeOk
	}
	if specialSpaceRune.Contains(text) {
		return specialNormalTypeSpace
	}

	// x, _ := utf8.DecodeRuneInString(string(text))
	// fmt.Printf("未找到字符: %x   %d\n", x, text)
	return specialNormalTypeNotMatch
}
func specialAbnormalReplace(text string, replace string) (string, string) {
	textArr := []rune(text)
	retArr := make([]rune, 0, len(textArr))
	errArr := make([]rune, 0, len(textArr))
	replaceRune := []rune(replace)
	spaceRune := []rune(" ")
	for _, r := range textArr {
		normalType := specialNormal(r)
		switch normalType {
		case specialNormalTypeOk:
			retArr = append(retArr, r)
		case specialNormalTypeSpace:
			retArr = append(retArr, spaceRune...)
		case specialNormalTypeNo, specialNormalTypeNotMatch:
			retArr = append(retArr, replaceRune...)
			errArr = append(errArr, r)
		}
	}
	return string(retArr), string(errArr)
}

func SpecialAbnormalReplace(str string) string {
	ret, _ := specialAbnormalReplace(str, "?")
	return ret
}
func SpecialAbnormalReplaceWithInput(str string, replace string) string {
	ret, _ := specialAbnormalReplace(str, replace)
	return ret
}
func SpecialAbnormalReplaceAndErrorText(str string) (string, string) {
	return specialAbnormalReplace(str, "?")
}
func SpecialAbnormalReplaceAndErrorTextWithInput(str string, replace string) (string, string) {
	return specialAbnormalReplace(str, replace)
}
