package xconstant

// 时间格式化
const (
	TimeParseS         = "05"
	TimeParseM         = "04"
	TimeParseH         = "15"
	TimeParseDay       = "02"
	TimeParseMonth     = "01"
	TimeParseYear      = "2006"
	TimeParseMS        = "04:05"
	TimeParseHM        = "15:04"
	TimeParseHMS       = "15:04:05"
	TimeParseYMD       = "2006-01-02"
	TimeParseDMY       = "02/01/2006"
	TimeParseMDHM      = "01-02 15:04"
	TimeParseDHM       = "02 15:04"
	TimeParseYMDH      = "2006-01-02 15"
	TimeParseYMDHM     = "2006-01-02 15:04"
	TimeParseYMDHMS    = "2006-01-02 15:04:05"
	TimeParseYMDHMSSSS = "2006-01-02 15:04:05.000"
	TimeParseDMYH      = "02/01/2006 15"
	TimeParseDMYHM     = "02/01/2006 15:04"
	TimeParseDMYHMS    = "02/01/2006 15:04:05"
	TimeParseDMYHMSSSS = "02/01/2006 15:04:05.000"
)

const (
	GoTimeParseDMYHMS = "%d/%m/%Y %H:%M:%S"
	GoTimeParseYMDHMS = "%Y-%m-%d %H:%M:%S"
)

var DateTimeFormat = map[string]string{
	GoTimeParseDMYHMS: TimeParseDMYHMS,
	GoTimeParseYMDHMS: TimeParseYMDHMS,
}
