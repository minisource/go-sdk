package notifier

import (
	"github.com/minisource/go-sdk/notifier/models"
	"github.com/minisource/go-common/http/helper"
)

var notifierService *NotifierService

type NotifierService struct {
	client *helper.APIClient
}

func NewNotifireService(client *helper.APIClient) {
	notifierService = &NotifierService{
		client: client,
	}
}

func GetNotifierService() *NotifierService {
	return notifierService
}

func (s *NotifierService) SendSMS(req models.SMSRequest) (error) {
	err := s.client.PostJSON(SMSRouter, req, nil)
    if err != nil {
        return err
    }

	return nil
}
