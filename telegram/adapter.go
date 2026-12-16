package telegram

import (
	"context"
	"fmt"
	"regexp"
	"sao/types"
	"sao/world"
	"strconv"
	"strings"
	"sync"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
)

var World *world.World
var Outbound = make(chan types.OutbundMessage, 50)

// Telegram limits callback_data to 64 bytes; shortCallbacks maps short keys to full callback payloads.
var (
	callbackMu     sync.Mutex
	shortCallbacks = make(map[string]string)
)

func encodeCallback(data string) string {
	if len(data) <= 64 {
		return data
	}
	key := "cb:" + uuid.NewString()[:8]
	callbackMu.Lock()
	shortCallbacks[key] = data
	callbackMu.Unlock()
	return key
}

func decodeCallback(data string) string {
	if !strings.HasPrefix(data, "cb:") {
		return data
	}
	callbackMu.Lock()
	defer callbackMu.Unlock()
	if full, ok := shortCallbacks[data]; ok {
		delete(shortCallbacks, data)
		return full
	}
	return data
}

var (
	mdBoldRe = regexp.MustCompile(`\*\*(.+?)\*\*`)
	mdCodeRe = regexp.MustCompile("`([^`]+)`")
)

func formatTelegramText(s string) string {
	s = mdBoldRe.ReplaceAllString(s, "<b>$1</b>")
	s = mdCodeRe.ReplaceAllString(s, "<code>$1</code>")
	return s
}

func RenderMessage(msg types.Message) (string, *models.InlineKeyboardMarkup) {
	var sb strings.Builder

	if msg.Content != "" {
		sb.WriteString(formatTelegramText(msg.Content))
	}

	for _, e := range msg.Embeds {
		if sb.Len() > 0 {
			sb.WriteString("\n\n")
		}
		if e.Author != "" {
			sb.WriteString(fmt.Sprintf("<i>%s</i>\n", formatTelegramText(e.Author)))
		}
		if e.Title != "" {
			sb.WriteString(fmt.Sprintf("<b>%s</b>\n", formatTelegramText(e.Title)))
		}
		if e.Description != "" {
			sb.WriteString(formatTelegramText(e.Description))
			sb.WriteString("\n")
		}
		for _, f := range e.Fields {
			sb.WriteString(fmt.Sprintf("\n<b>%s</b>\n%s\n", formatTelegramText(f.Title), formatTelegramText(f.Description)))
		}
		if e.Footer != "" {
			sb.WriteString(fmt.Sprintf("\n<i>%s</i>", formatTelegramText(e.Footer)))
		}
	}

	text := strings.TrimSpace(sb.String())
	if text == "" {
		text = "..."
	}

	var rows [][]models.InlineKeyboardButton

	if len(msg.Buttons) > 0 {
		for i := 0; i < len(msg.Buttons); i += 3 {
			end := min(i+3, len(msg.Buttons))
			row := make([]models.InlineKeyboardButton, 0, end-i)
			for _, b := range msg.Buttons[i:end] {
				label := b.Label
				cb := encodeCallback(b.CustomID)
				if b.Disabled {
					label = "🔒 " + label
					cb = "noop"
				}
				row = append(row, models.InlineKeyboardButton{
					Text:         label,
					CallbackData: cb,
				})
			}
			rows = append(rows, row)
		}
	}

	for _, s := range msg.Selects {
		for _, opt := range s.Options {
			rows = append(rows, []models.InlineKeyboardButton{{
				Text:         opt.Label,
				CallbackData: encodeCallback(s.CustomId + ":" + opt.Value),
			}})
		}
	}

	var markup *models.InlineKeyboardMarkup
	if len(rows) > 0 {
		markup = &models.InlineKeyboardMarkup{InlineKeyboard: rows}
	}

	return text, markup
}

type tgTrackedMsg struct {
	chatID    int64
	messageID int
}

func worldMessageListener(ctx context.Context, b *bot.Bot) {
	tracked := make(map[string]tgTrackedMsg)

	for msg := range Outbound {
		chatID, err := strconv.ParseInt(msg.ChannelId, 10, 64)
		if err != nil {
			fmt.Println("telegram: invalid chat id:", msg.ChannelId)
			continue
		}

		text, markup := RenderMessage(msg.Message)

		if msg.UpdateKey != "" {
			if ref, ok := tracked[msg.UpdateKey]; ok {
				editParams := &bot.EditMessageTextParams{
					ChatID:    ref.chatID,
					MessageID: ref.messageID,
					Text:      text,
					ParseMode: models.ParseModeHTML,
				}
				if markup != nil {
					editParams.ReplyMarkup = markup
				} else {
					editParams.ReplyMarkup = &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{}}
				}
				if _, err := b.EditMessageText(ctx, editParams); err == nil {
					if msg.FinalizeUpdate {
						delete(tracked, msg.UpdateKey)
					}
					continue
				}
				delete(tracked, msg.UpdateKey)
			}

			params := &bot.SendMessageParams{
				ChatID:    chatID,
				Text:      text,
				ParseMode: models.ParseModeHTML,
			}
			if markup != nil {
				params.ReplyMarkup = markup
			}
			sent, err := b.SendMessage(ctx, params)
			if err != nil {
				fmt.Println("telegram: error sending tracked message:", err)
				continue
			}
			if !msg.FinalizeUpdate {
				tracked[msg.UpdateKey] = tgTrackedMsg{
					chatID:    chatID,
					messageID: sent.ID,
				}
			}
			continue
		}

		params := &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      text,
			ParseMode: models.ParseModeHTML,
		}
		if markup != nil {
			params.ReplyMarkup = markup
		}

		if _, err := b.SendMessage(ctx, params); err != nil {
			fmt.Println("telegram: error sending message:", err)
		}
	}
}
