package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"

	gamemodel "github.com/daniyargilimov/card_game_model"
	"github.com/gin-gonic/gin"
)

type TelegramHandler struct {
	services gamemodel.Telegram
}

func NewTelegramHandler(services gamemodel.Telegram) *TelegramHandler {
	return &TelegramHandler{services: services}
}

func (h *TelegramHandler) InitRoutes() *gin.Engine {
	router := gin.New()
	router.POST("/infoSocket", h.infoSocketHandler)
	router.GET("/socketStartup", h.socketStartupHandler)
	// router.GET("/refreshFail", h.RefreshFail)
	// router.GET("/refreshSuccess", h.RefreshSuccess)
	router.GET("/paymentFail", nil)      //no need of this
	router.GET("/paymentSuccess", nil)   //no need of this
	router.POST("/deleteStuckRoom", nil) //no need of this

	return router
}

// func (h *TelegramHandler) deleteStuckRoomHandler(c *gin.Context) {
// 	bodyBytes, err := ioutil.ReadAll(c.Request.Body)
// 	if err != nil {
// 		defaultErrorHandler(c, err)
// 		return
// 	}

// 	c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))

// 	body := &model.StuckRoomInfo{}
// 	if err := json.NewDecoder(c.Request.Body).Decode(body); err != nil {
// 		fmt.Println("could not decode request body", err)
// 		return
// 	}

// 	if err := h.services.ServiceTelegram.SendMessageDelete(body.Inform); err != nil {
// 		log.Print(err)
// 		return
// 	}
// }

func (h *TelegramHandler) socketStartupHandler(c *gin.Context) {
	if err := h.services.BroadcastMessage("socket restart happened"); err != nil {
		return
	}
}

func (h *TelegramHandler) infoSocketHandler(c *gin.Context) {
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		// defaultErrorHandler(c, err)
		return
	}

	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	body := &RequestMessageTelegram{}
	if err := json.NewDecoder(c.Request.Body).Decode(body); err != nil {
		fmt.Println("could not decode request body", err)
		return
	}

	commandSended := strings.ToLower(body.Message.Text)

	switch commandSended {
	case "/start":
		if err := h.services.Create(body.Message.Chat.ID); err != nil {
			log.Print(err)
			return
		}
		mes, err := h.services.GetMessage("lsof")
		if err != nil {
			return
		}
		if err := h.services.SendMessage(body.Message.Chat.ID, mes); err != nil {
			log.Print(err)
			return
		}
	case "/stop":
		if err := h.services.Delete(body.Message.Chat.ID); err != nil {
			return
		}
	case "/doc":

		if err := h.services.Doc(body.Message.Chat.ID); err != nil {
			log.Print(err.Error())
			return
		}
	}
}
