package telegram

import "errors"

var ErrUpdateNoChat = errors.New("update does not contain chat")

func (u Update) ChatID() (int64, error) {
	switch {
	case u.Message != nil:
		return u.Message.Chat.ID, nil
	case u.CallbackQuery != nil:
		return u.CallbackQuery.Message.Chat.ID, nil
	default:
		return 0, ErrUpdateNoChat
	}
}
