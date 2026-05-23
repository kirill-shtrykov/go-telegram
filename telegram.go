package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	log "log/slog"
	"net/http"
)

const apiURL = "https://api.telegram.org"

var (
	ErrUnsupportedMethod = errors.New("unsupported method")
	ErrRequestCreation   = errors.New("error creating request")
	ErrRequestSending    = errors.New("error sending request")
	ErrBodyReading       = errors.New("error read body")
	ErrJSONMarshaling    = errors.New("error marshaling JSON")
	ErrJSONUnmarshaling  = errors.New("error unmarshaling JSON")
	ErrBotInfoGetting    = errors.New("error getting bot info")
)

type Response struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
}

func makeRequest(method string, url string, data []byte) ([]byte, error) {
	var (
		req *http.Request
		err error
	)

	switch method {
	case http.MethodPost:
		b := bytes.NewReader(data)
		req, err = http.NewRequestWithContext(context.Background(), http.MethodPost, url, b)
	case http.MethodGet:
		req, err = http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedMethod, method)
	}

	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRequestCreation, err)
	}

	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRequestSending, err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBodyReading, err)
	}

	log.Debug("Response", log.String("status", res.Status), log.String("body", string(body)))

	return body, nil
}

func Get(url string) ([]byte, error) {
	return makeRequest(http.MethodGet, url, nil)
}

func Post(url string, data []byte) ([]byte, error) {
	return makeRequest(http.MethodPost, url, data)
}

type Client struct {
	token string
}

func (c *Client) fullMethodURL(location string) string {
	return apiURL + "/bot" + c.token + "/" + location
}

func (c *Client) Token() string {
	return c.token
}

func (c *Client) GetMe() (*User, error) {
	var (
		r Response
		u User
	)

	url := c.fullMethodURL("getMe")

	d, err := Get(url)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBotInfoGetting, err)
	}

	if err := json.Unmarshal(d, &r); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrJSONUnmarshaling, err)
	}

	if err := json.Unmarshal(r.Result, &u); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrJSONUnmarshaling, err)
	}

	return &u, nil
}

func (c *Client) SendMessage(message *OutgoingMessage) ([]byte, error) {
	url := c.fullMethodURL("sendMessage")

	body, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrJSONMarshaling, err)
	}

	return Post(url, body)
}

func (c *Client) EditMessageText(message *EditedMessageText) ([]byte, error) {
	url := c.fullMethodURL("editMessageText")

	body, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrJSONMarshaling, err)
	}

	return Post(url, body)
}

func (c *Client) EditMessageReplyMarkup(message *EditedMessageReplyMarkup) ([]byte, error) {
	url := c.fullMethodURL("editMessageReplyMarkup")

	body, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrJSONMarshaling, err)
	}

	return Post(url, body)
}

func (c *Client) SendCallbackAnswer(answer *CallbackAnswer) ([]byte, error) {
	url := c.fullMethodURL("answerCallbackQuery")

	body, err := json.Marshal(answer)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrJSONMarshaling, err)
	}

	return Post(url, body)
}

func NewClient(token string) (*Client, error) {
	c := &Client{token: token}

	_, err := c.GetMe()
	if err != nil {
		return nil, err
	}

	return c, nil
}

func NewInlineKeyboard(buttons [][]InlineKeyboardButton) *InlineKeyboardMarkup {
	return &InlineKeyboardMarkup{InlineKeyboard: buttons}
}

func NewCallbackAnswer(
	callbackQueryID string,
	text string,
	showAlert bool,
	url string,
	cacheTime int,
) *CallbackAnswer {
	return &CallbackAnswer{
		CallbackQueryID: callbackQueryID,
		Text:            text,
		ShowAlert:       showAlert,
		URL:             url,
		CacheTime:       cacheTime,
	}
}

func NewMessage(
	chatID int64,
	messageThreadID int,
	text string,
	parseMode string,
	entities []MessageEntity,
	linkPreviewOptions LinkPreviewOptions,
	replyParameters ReplyParameters,
	replyMarkup interface{},
) *OutgoingMessage {
	return &OutgoingMessage{
		ChatID:             chatID,
		MessageThreadID:    messageThreadID,
		Text:               text,
		ParseMode:          parseMode,
		Entities:           entities,
		LinkPreviewOptions: linkPreviewOptions,
		ReplyParameters:    replyParameters,
		ReplyMarkup:        replyMarkup,
	}
}

func NewTextMessage(chatID int64, text string) *OutgoingMessage {
	return NewMessage(chatID, 0, text, "", nil, LinkPreviewOptions{}, ReplyParameters{}, nil)
}
