package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/configs"
	"github.com/amirrajj-dev/go-notes-crud/internal/db"
	"github.com/amirrajj-dev/go-notes-crud/internal/server"
)

func Bootstrap(){
	configs.LoadConfig()
	db.ConnectToDb()
	router := server.NewServer()
	srv := &http.Server{
		Addr: configs.Configs.PORT,
		Handler: router,
		ReadTimeout: 15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}

	go func ()  {
		log.Printf("server is up and running on port %s" , configs.Configs.PORT)
		if err := srv.ListenAndServe();err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}	
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit , syscall.SIGTERM , syscall.SIGINT)
	<-quit
	log.Println("shuting down server ... 📝")

	ctx , cancel := context.WithTimeout(context.Background() , 5 * time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx);err != nil {
		log.Fatalf("server forced to shutdown : %s" , err)
	}
	db.DisconnectFromDb()
	log.Println("server exited")
}