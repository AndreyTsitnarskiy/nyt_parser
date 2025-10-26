package main

// import (
// 	"fmt"
// 	"log"

// 	telebot "gopkg.in/telebot.v3"
// )

// func main() {
// 	bot, err := telebot.NewBot(telebot.Settings{
// 		Token: "7869200953:AAEeicRou9G2pry22pVJ0f0nMndCYP_lZMI",
// 	})
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	bot.Handle(telebot.OnChannelPost, func(c telebot.Context) error {
// 		chat := c.Chat()
// 		fmt.Printf("Channel ID: %d\n", chat.ID)
// 		fmt.Printf("Channel Title: %s\n", chat.Title)
// 		return nil
// 	})

// 	fmt.Println("Waiting for channel posts...")
// 	bot.Start()
// }
