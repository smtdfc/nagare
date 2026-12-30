package apperrors

var (
	ErrChannelNotFound           = NewError("Channel not found", 404)
	ErrChannelDisabled           = NewError("Channel is disabled", 403)
	ErrChannelMessagesNotAllowed = NewError("Channel does not allow messages", 403)
	ErrCreateChannelFailed       = NewError("Cannot create a channel at this time", 400)
	ErrGetChannelFailed          = NewError("Cannot get the channel at this time", 400)
	ErrListChannelsFailed        = NewError("Cannot list channels at this time", 400)
	ErrUpdateChannelFailed       = NewError("Cannot update the channel at this time", 400)
	ErrDeleteChannelFailed       = NewError("Cannot delete the channel at this time", 400)
)
