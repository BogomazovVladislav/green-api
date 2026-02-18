package sendFile

type File struct {
	Phone            string `json:"phone"`
	UrlFile          string `json:"urlFile"`
	FileName         string `json:"fileName"`
	IdInstance       string `json:"idInstance"`
	ApiTokenInstance string `json:"apiTokenInstance"`
}

func NewFile(phone, urlFile, fileName string) *File {
	return &File{
		Phone:    formatChatID(phone),
		UrlFile:  urlFile,
		FileName: fileName,
	}
}

func formatChatID(phone string) string {
	return phone + "@c.us"
}

func (d *File) FormatPayload() map[string]string {
	return map[string]string{
		"chatId":   d.Phone,
		"urlFile":  d.UrlFile,
		"fileName": d.FileName,
	}
}
