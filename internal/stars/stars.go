package stars

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// CreateInvoice creates a Telegram Stars invoice (XTR).
func CreateInvoice(chatID int64, title, description, payload string, amount int) tgbotapi.InvoiceConfig {
	prices := []tgbotapi.LabeledPrice{{Label: title, Amount: amount}}
	invoice := tgbotapi.NewInvoice(chatID, title, description, payload, "", "", "XTR", prices)
	return invoice
}

// CreateInvoiceWithButton creates an invoice and appends an inline URL button if provided.
func CreateInvoiceWithButton(chatID int64, title, description, payload, buttonText, buttonURL string, amount int) tgbotapi.InvoiceConfig {
	invoice := CreateInvoice(chatID, title, description, payload, amount)
	if buttonText != "" && buttonURL != "" {
		keyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonURL(buttonText, buttonURL),
			),
		)
		invoice.ReplyMarkup = &keyboard
	}
	return invoice
}

// AnswerPreCheckoutQuery constructs a pre-checkout response for Telegram.
func AnswerPreCheckoutQuery(preCheckoutQueryID string, ok bool, errorMessage string) tgbotapi.PreCheckoutConfig {
	return tgbotapi.PreCheckoutConfig{
		PreCheckoutQueryID: preCheckoutQueryID,
		OK:                 ok,
		ErrorMessage:       errorMessage,
	}
}
