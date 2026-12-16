package apperrors

var (
	ErrGetSettingsFailed    = NewError("Cannot get settings at this time", 400)
	ErrUpdateSettingsFailed = NewError("Cannot update settings at this time", 400)
)
