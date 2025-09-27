package main

import (
	"github.com/deenikarim/sauri"
	"log"
	"myapp/cmd/server/app"
	"myapp/internal/controller"
	"myapp/internal/middleware"
	"myapp/internal/model"
	"myapp/internal/route"
	"os"
)

// InitApp initialize the sauri module for the new project
func InitApp() *app.Application {
	// Get the current working directory
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	// initialize the sauri module
	saur := &sauri.Sauri{}
	err = saur.NewApp(wd)
	if err != nil {
		log.Fatal(err)
	}

	saur.AppName = "myapp"

	myMiddleware := &middleware.Middleware{
		AppSauri: saur,
	}
	myController := &controller.Controller{AppCont: saur}

	// populate the application struct type
	appInit := &app.Application{
		AppSauri:      saur,
		AppController: myController,
		Middleware:    myMiddleware,
	}

	//add user defined routes to the existing default-built in routes from sauri package
	appInit.AppSauri.Router = route.Routes(appInit)

	appInit.Models = model.NewDBSession(appInit.AppSauri.DBConn.SqlConnPool)

	// populating the models in the controller type
	myController.Models = appInit.Models
	myMiddleware.Models = appInit.Models

	return appInit
}
