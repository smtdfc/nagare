package apperrors

var (
	ErrAdapterNotFound           = NewError("Agent adapter not found", 400)
	ErrModelNotFound             = NewError("Model not found", 404)
	ErrModelQuotaExceed          = NewError("You have reached the usage limit for this model. Please check with your model provider or contact them.", 429)
	ErrModelProviderResponse     = NewError("The model provider returned an error", 400)
	ErrAddModelProviderFailed    = NewError("Cannot add a new model provider at this time", 400)
	ErrModelProviderNotFound     = NewError("Model provider not found", 404)
	ErrGetModelProviderFailed    = NewError("Cannot get the model provider at this time", 400)
	ErrListModelProvidersFailed  = NewError("Cannot list model providers at this time", 400)
	ErrUpdateModelProviderFailed = NewError("Cannot update the model provider at this time", 400)
	ErrDeleteModelProviderFailed = NewError("Cannot delete the model provider at this time", 400)
)
