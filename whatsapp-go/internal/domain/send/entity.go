package send

type Message struct {
	Phone            string `json:"phone"`
	Message          string `json:"message"`
	IdInstance       string `json:"idInstance"`
	ApiTokenInstance string `json:"apiTokenInstance"`
}

func NewMessage(phone, message string) *Message {
	return &Message{
		Phone:   formatChatID(phone),
		Message: message,
	}
}

func formatChatID(phone string) string {
	return phone + "@c.us"
}

func (d *Message) FormatPayload() map[string]string {
	return map[string]string{
		"chatId":  d.Phone,
		"message": d.Message,
	}
}
