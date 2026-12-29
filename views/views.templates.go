package views

import (
	"fmt"
	"html/template"
	"runtime/debug"
	"simulation-client/errors"
	"simulation-client/logging"
	"simulation-client/models"
)

func ViewedObjects[T models.Object](u models.User, objectType string) *[]T {
	return (*u.GetViewedStage())[objectType].Table.(*[]T)
}

func ComparedObjects[T models.Object](u models.User, objectType string) *[]T {
	return (*u.GetComparatorStage())[objectType].Table.(*[]T)
}

func ViewedObject[T models.Object](u models.User, objectType string, id int) *T {
	// fmt.Println("ViewedObject was asked to display an object of type ", objectType)
	objectList := (*u.GetViewedStage())[objectType].Table.(*[]T)
	for i := 0; i < len(*objectList); i++ {
		o := (*objectList)[i]
		if id == o.GetId() {
			return &o
		}
	}
	return nil
}

func ComparedObject[T models.Object](u models.User, objectType string, id int) *T {
	objectList := (*u.GetComparatorStage())[objectType].Table.(*[]T)
	for i := 0; i < len(*objectList); i++ {
		o := (*objectList)[i]
		if id == o.GetId() {
			return &o
		}
	}
	return nil
}

type FlexibleIndexPanel struct {
	ID           string // e.g. "commodities", "industry", "class"
	Dimension    string // e.g. "Size", "Value", "Price" (empty if N/A)	
	Title        string // e.g. "Commodities", "Industries (Size)"
	DrilldownURL string // Route to the single-table drill-down view
	WidthClass   string // W3.CSS column class, e.g. "w3-col l12" or "w3-col l6"
}

// Commonly-used Views to pass into templates
type TemplateData struct {
	Title              string
	Simulations        *[]models.Manager
	Templates          *[]models.Manager
	CommodityViews     *[]Viewer
	IndustryViews      *[]Viewer
	ClassViews         *[]Viewer
	IndustryStockViews *[]Viewer
	ClassStockViews    *[]Viewer
	Trace              *[]template.HTML // exported directly as safe HTML
	Count              int
	Username           string
	State              string
	SetPriceMode       string
	ViewedState        string
	ComparatorState    string
	DisplayDimension   string
	Message            string
	PanelOrder   	   []string
	Catalog      	   map[string]PanelSpec
	CatalogOrder 	   []string
}

// Supplies data to pass into Templates for display
//
//		u: a user
//
//		returns:
//	     if the user has no simulations, just the template list
//	     otherwise, the output data the users current simulation
func CreateTemplateData(u *models.User, message string) (templateData TemplateData) {
// Safely catch any data corruption panic
	if u == nil {
		u = &models.User{}
	}

// ORPHAN GUARD: Verify the active simulation actually exists in local memory
	if u.CurrentSimulationID != 0 && u.GetCurrentSimulation() == nil {
		logging.TraceInfof(logging.BrightYellow, "Orphaned simulationID %d detected for user %s. Resetting to 0.", u.CurrentSimulationID, u.UserName)
		u.CurrentSimulationID = 0
		
		// TODO: Fire a background call to tell the API server to clear the orphaned pointer too
		// go api.ClearCurrentSimulation(u.UserName)
	}

	defer func() {
		if r := recover(); r != nil {
			stackTrace := debug.Stack()
			
			// 1. Export the internal state memory to a text log file
			logFile := errors.WriteCorruptionLog(u, r, stackTrace)
			
			logging.TraceErrorf("CRITICAL DATA CORRUPTION CAUGHT. Log exported to: %s", logFile)
			
			// 2. Override the response to gracefully degrade and inform the user
			failMessage := fmt.Sprintf(
				"Data corruption detected inside your user profile. Please send the log file '%s' to the developer to resolve this.",
				logFile,
			)
			if message != "" {
				failMessage = message + " | " + failMessage
			}

			username := "UNKNOWN"
			if u != nil {
				username = u.UserName
			}

			// 3. Populate a clean, flat fallback structure so the Go client UI stays alive
			templateData = TemplateData{
				Title:              "Profile System Error",
				Simulations:        nil,
				Templates:          &models.TemplateList,
				Count:              0,
				Username:           username,
				State:              "CORRUPTED",
				SetPriceMode:       "Auto",
				DisplayDimension:   "Size",
				ViewedState:        "CORRUPTED",
				ComparatorState:    "CORRUPTED",
				CommodityViews:     nil,
				IndustryViews:      nil,
				IndustryStockViews: nil,
				ClassStockViews:    nil,
				Trace:              nil,
				Message:            failMessage, // Displayed safely inside UI status message zone
				Catalog:            FlexibleIndexCatalog,
				CatalogOrder:       FlexibleIndexCatalogOrder,				
			}
		}
	}()

	logging.TraceInfof(logging.BrightYellow, "TemplateData is retrieving data for user %s with simulationID %d", u.UserName, u.CurrentSimulationID)
	if u.CurrentSimulationID == 0 {
		logging.TraceInfo(logging.BrightYellow, "User has no simulations")
		return TemplateData{
			Title:              "No simulations",
			Simulations:        nil,
			Templates:          &models.TemplateList,
			Count:              0,
			Username:           u.UserName,
			State:              "UNKNOWN",
			SetPriceMode:       "Auto",
			DisplayDimension:   "Size",
			ViewedState:        "UNKNOWN",
			ComparatorState:    "UNKNOWN",
			CommodityViews:     nil,
			IndustryViews:      nil,
			IndustryStockViews: nil,
			ClassStockViews:    nil,
			Trace:              nil,
			Message:            message,
			Catalog:            FlexibleIndexCatalog,
			CatalogOrder:       FlexibleIndexCatalogOrder,			
		}
	}

	// if the simulation exists, retrieve the data from the current simulation
	// i.e. retrieve comparator and viewed records for all data objects
	// to prepare for entry into Views in the DisplayData object

	// uncomment for diagnostics
	// manager := u.GetCurrentSimulation().Manager
	// fmt.Println("***Manager is ", manager.Write())

	cv := ViewedObjects[models.Commodity](*u, `commodities`)
	cc := ComparedObjects[models.Commodity](*u, `commodities`)
	iv := ViewedObjects[models.Industry](*u, `industries`)
	ic := ComparedObjects[models.Industry](*u, `industries`)
	clv := ViewedObjects[models.Class](*u, `classes`)
	clc := ComparedObjects[models.Class](*u, `classes`)
	isv := ViewedObjects[models.IndustryStock](*u, `industry_stocks`)
	isc := ComparedObjects[models.IndustryStock](*u, `industry_stocks`)
	csv := ViewedObjects[models.ClassStock](*u, `class_stocks`)
	csc := ComparedObjects[models.ClassStock](*u, `class_stocks`)

	// Create the DisplayData object from the retrieved data and return it to the caller
	templateData = TemplateData{
		Title:              "Hello",
		Templates:          &models.TemplateList,
		Username:           u.UserName,
		State:              u.CurrentState(),
		SetPriceMode:       u.SetPriceMode(),
		DisplayDimension:   u.DisplayDimension(),
		ViewedState:        u.ViewedState(),
		ComparatorState:    u.ComparatorState(),
		CommodityViews:     CommodityViews(cv, cc),
		IndustryViews:      IndustryViews(iv, ic),
		ClassViews:         ClassViews(clv, clc),
		IndustryStockViews: IndustryStockViews(isv, isc),
		ClassStockViews:    ClassStockViews(csv, csc),
		Message:            message,
		Catalog:            FlexibleIndexCatalog,
		CatalogOrder:       FlexibleIndexCatalogOrder,			
	}

	return templateData
}
