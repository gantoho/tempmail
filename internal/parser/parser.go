package parser

import (
	"encoding/base64"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"time"

	"tempmail/internal/models"

	"github.com/google/uuid"
)

func Parse(from, to string, raw []byte) (*models.Email, error) {
	msg, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		log.Printf("mail.ReadMessage error: %v, falling back to simple parse", err)
		return simpleParse(from, to, raw)
	}

	subject := decodeMimeHeader(msg.Header.Get("Subject"))
	fromAddr := decodeMimeHeader(msg.Header.Get("From"))
	toAddr := decodeMimeHeader(msg.Header.Get("To"))

	if fromAddr == "" {
		fromAddr = from
	}
	if toAddr == "" {
		toAddr = to
	}

	contentType := msg.Header.Get("Content-Type")
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = "text/plain"
		params = map[string]string{}
	}

	var body string
	var bodyType string

	if strings.HasPrefix(mediaType, "multipart/") {
		body, bodyType = parseMultipart(msg.Body, params["boundary"])
	} else {
		body, bodyType = parseSinglePart(msg.Body, mediaType, msg.Header)
	}

	if bodyType == "" {
		bodyType = "text"
	}

	email := &models.Email{
		ID:       uuid.New().String()[:8],
		From:     fromAddr,
		To:       toAddr,
		Subject:  subject,
		Body:     body,
		BodyType: bodyType,
		Date:     time.Now(),
	}
	return email, nil
}

func simpleParse(from, to string, raw []byte) (*models.Email, error) {
	rawStr := string(raw)
	lines := strings.Split(rawStr, "\n")
	var subject, body string
	inBody := false
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "Subject: ") {
			subject = decodeMimeHeader(strings.TrimPrefix(line, "Subject: "))
		} else if line == "" && !inBody {
			inBody = true
		} else if inBody {
			body += line + "\n"
		}
	}
	body = strings.TrimSpace(body)
	bodyType := "text"
	if strings.Contains(body, "<") && strings.Contains(body, ">") {
		bodyType = "html"
		body = "<pre>" + body + "</pre>"
	}

	email := &models.Email{
		ID:       uuid.New().String()[:8],
		From:     from,
		To:       to,
		Subject:  subject,
		Body:     body,
		BodyType: bodyType,
		Date:     time.Now(),
	}
	return email, nil
}

func decodeMimeHeader(header string) string {
	if header == "" {
		return ""
	}
	dec := mime.WordDecoder{}
	decoded, err := dec.DecodeHeader(header)
	if err != nil {
		return header
	}
	return decoded
}

func parseMultipart(body io.Reader, boundary string) (string, string) {
	if boundary == "" {
		data, _ := io.ReadAll(body)
		return string(data), "text"
	}
	mr := multipart.NewReader(body, boundary)
	var htmlBody, textBody string
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		partContentType := part.Header.Get("Content-Type")
		mediaType, _, _ := mime.ParseMediaType(partContentType)
		partBody, _ := io.ReadAll(part)
		decoded := decodeContent(partBody, part.Header.Get("Content-Transfer-Encoding"))

		if strings.HasPrefix(mediaType, "text/html") {
			htmlBody = string(decoded)
		} else if strings.HasPrefix(mediaType, "text/plain") {
			textBody = string(decoded)
		}
	}
	if htmlBody != "" {
		return htmlBody, "html"
	}
	if textBody != "" {
		return "<pre>" + textBody + "</pre>", "text"
	}
	return "(empty)", "text"
}

func parseSinglePart(body io.Reader, mediaType string, header mail.Header) (string, string) {
	data, _ := io.ReadAll(body)
	encoding := header.Get("Content-Transfer-Encoding")
	decoded := decodeContent(data, encoding)

	if strings.HasPrefix(mediaType, "text/html") {
		return string(decoded), "html"
	}
	return "<pre>" + string(decoded) + "</pre>", "text"
}

func decodeContent(data []byte, encoding string) []byte {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "base64":
		dst := make([]byte, base64.StdEncoding.DecodedLen(len(data)))
		n, err := base64.StdEncoding.Decode(dst, data)
		if err != nil {
			dst2 := make([]byte, base64.RawStdEncoding.DecodedLen(len(data)))
			n2, err2 := base64.RawStdEncoding.Decode(dst2, data)
			if err2 == nil {
				return dst2[:n2]
			}
			return data
		}
		return dst[:n]
	case "quoted-printable":
		reader := quotedprintable.NewReader(strings.NewReader(string(data)))
		decoded, err := io.ReadAll(reader)
		if err != nil {
			return data
		}
		return decoded
	default:
		return data
	}
}