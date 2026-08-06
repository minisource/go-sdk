package notifier

const (
	// SMS
	SMSRouter = "/api/v1/sms"

	// ServiceSendPath is the service-to-service notification endpoint.
	// Requires a service token with the "notifications:send" scope.
	ServiceSendPath = "/v1/service/notifications/send"
)