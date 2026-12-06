package e2e

import (
	"time"

	"github.com/mxschmitt/playwright-go"
	"github.com/ockendenjo/ale-trail/pkg/data"
	"github.com/ockendenjo/ale-trail/pkg/generator"
	"github.com/ockendenjo/ale-trail/pkg/report"
	"github.com/ockendenjo/handler"
	g "github.com/onsi/ginkgo/v2"
	"github.com/stretchr/testify/assert"
)

var _ = TestCase("001", "Perform user actions on website", func() {
	var (
		t        g.FullGinkgoTInterface
		page     playwright.Page
		lh       *LogHelper
		file     *data.File
		now      time.Time
		adminKey string
		s4Key    string
		email    string
	)

	g.BeforeAll(func() {
		t = g.GinkgoT()
		lh = NewLogHelper(t)
		email = handler.MustGetEnv("E2E_TEST_EMAIL")
	})

	g.Context("reset data file", func() {
		g.It("should clear S3 bucket", func() {
			lh.ClearS3Bucket()
		})

		g.It("should upload data into S3", func() {
			now = time.Now()
			tm := now.AddDate(0, 0, -3)
			df := generator.NewFile(tm)
			dfp := &df
			setPreviousDays(dfp)
			lh.PutDataFile(dfp)
			file = dfp
			adminKey = df.AdminKey
		})

		g.It("should wait for the same file to be returned", func() {
			lh.AwaitDataFile(func(file *data.File) bool {
				return file.AdminKey == adminKey
			})
		})
	})

	g.It("should load the home page", func() {
		page = LoadHomePage(t)
		assert.NotNil(t, file)

		text, err := page.GetByText("Every day between now and the wassail").TextContent()
		assert.NoError(t, err)
		assert.Contains(t, text, "goodies")
	})

	g.It("should show that stashers are needed", func() {
		vis, err := page.GetByTestId("hosts-needed").IsVisible()
		assert.NoError(t, err)
		assert.True(t, vis)
	})

	g.Context("Set stasher details", func() {
		var dateStr string
		var card playwright.Locator

		g.BeforeAll(func() {
			dateStr = now.AddDate(0, 0, 1).Format(time.DateOnly)
			card = page.GetByTestId(dateStr)
		})

		g.It("should check card contains expected text", func() {
			text, err := card.InnerText()
			assert.NoError(t, err)
			assert.Contains(t, text, "Stasher needed")
		})

		g.It("should click a card", func() {
			err := card.Click()
			assert.NoError(t, err)
		})

		g.It("should check URL", func() {
			AwaitURL(t, page, dateStr+"/stasher")
		})

		g.It("should enter details in the form", func() {
			FillFormControlInput(t, page, "name", "Harry Trotter")
			FillFormControlInput(t, page, "email", email)
			SubmitForm(t, page)
		})

		g.It("should show saved message", func() {
			AwaitVisible(t, page, "div[data-testid='state-loaded']")
		})

		g.It("should validate the data file has been updated", func() {
			file := lh.AwaitDataFile(func(file *data.File) bool {
				return file.Stashes[4].Stasher != nil
			})
			s4 := file.Stashes[4]
			assert.Equal(t, "Harry Trotter", s4.Stasher.Name)
			assert.Equal(t, email, s4.Stasher.Email)
			s4Key = s4.StashKey
		})

		g.It("should validate card on home page is updated", func() {
			NavigateTo(t, page, "")
			card = page.GetByTestId(dateStr)
			text, err := card.InnerText()
			assert.NoError(t, err)
			assert.NotContains(t, text, "Stasher needed")
		})
	})

	g.Context("Set stash location using URL", func() {
		const (
			description = "Base of tree at west end of the meadows"
			w3w         = "///assets.grab.clouds"
			lat         = "55.941921"
			lon         = "-3.199647"
			contents    = "2 tins of Jarl"
		)

		var dateStr string

		g.BeforeAll(func() {
			dateStr = now.AddDate(0, 0, 1).Format(time.DateOnly)
		})

		g.It("Should go to stash location page", func() {
			urlPath := dateStr + "/location?key=" + s4Key
			NavigateTo(t, page, urlPath)

			AwaitVisible(t, page, "input#lat")
			AwaitVisible(t, page, "input#lon")
		})

		g.It("Should fill form", func() {
			FillFormControlInput(t, page, "w3w", w3w)
			FillFormControlInput(t, page, "lat", lat)
			FillFormControlInput(t, page, "lon", lon)
			FillTextarea(t, page, "description", description)
			FillTextarea(t, page, "contents", contents)
			SubmitForm(t, page)
		})

		g.It("should show success message", func() {
			AwaitVisible(t, page, "div[data-testid='state-saved']")
		})

		g.It("should validate the data file has been updated", func() {
			file := lh.AwaitDataFile(func(file *data.File) bool {
				return file.Stashes[4].Details != nil
			})
			deets := file.Stashes[4].Details

			exp := data.Details{
				Contents:    contents,
				Description: description,
				Lat:         55.941921,
				Lon:         -3.199647,
				W3W:         "assets.grab.clouds",
			}
			assert.Equal(t, exp, *deets)
		})

		g.It("should click edit again", func() {
			err := page.GetByTestId("edit-again").Click()
			assert.NoError(t, err)

			AwaitVisible(t, page, "input#lat")
		})

		g.It("should go back to home page", func() {
			err := page.GetByTestId("home-link").Click()
			assert.NoError(t, err)
		})
	})

	g.Context("Set stasher (conflict)", func() {
		var dateStr string
		var card playwright.Locator

		g.BeforeAll(func() {
			dateStr = now.AddDate(0, 0, 2).Format(time.DateOnly)
			card = page.GetByTestId(dateStr)
		})

		g.It("should check card contains expected text", func() {
			text, err := card.InnerText()
			assert.NoError(t, err)
			assert.Contains(t, text, "Stasher needed")
		})

		g.It("should click a card", func() {
			err := card.Click()
			assert.NoError(t, err)
		})

		g.It("should check URL", func() {
			AwaitURL(t, page, dateStr+"/stasher")
		})

		g.It("should update data file directly", func() {
			file = lh.GetDataFile()
			s5 := file.Stashes[5]
			s5.Stasher = &data.Stasher{
				Name:  "Stasher Baron Cohen",
				Email: email,
			}
			lh.PutDataFile(file)
		})

		g.It("should wait for the same file to be returned", func() {
			lh.AwaitDataFile(func(file *data.File) bool {
				return file.Stashes[5].Stasher != nil
			})
		})

		g.It("should enter details in the form", func() {
			FillFormControlInput(t, page, "name", "Harry Trotter")
			FillFormControlInput(t, page, "email", email)
			SubmitForm(t, page)
		})

		g.It("should show saved message", func() {
			AwaitVisible(t, page, "div[data-testid='state-conflict']")
		})

		g.It("should go back to home page", func() {
			err := page.GetByTestId("home-link").Click()
			assert.NoError(t, err)
		})
	})

	g.Context("Set and delete stasher", func() {
		var dateStr string
		var card playwright.Locator
		var s6Key string

		g.BeforeAll(func() {
			dateStr = now.AddDate(0, 0, 3).Format(time.DateOnly)
			card = page.GetByTestId(dateStr)
		})

		g.It("should check card contains expected text", func() {
			text, err := card.InnerText()
			assert.NoError(t, err)
			assert.Contains(t, text, "Stasher needed")
		})

		g.It("should click a card", func() {
			err := card.Click()
			assert.NoError(t, err)
		})

		g.It("should check URL", func() {
			AwaitURL(t, page, dateStr+"/stasher")
		})

		g.It("should enter details in the form", func() {
			FillFormControlInput(t, page, "name", "Harry Trotter")
			FillFormControlInput(t, page, "email", email)
			SubmitForm(t, page)
		})

		g.It("should show saved message", func() {
			AwaitVisible(t, page, "div[data-testid='state-loaded']")
		})

		g.It("should validate the data file has been updated", func() {
			file := lh.AwaitDataFile(func(file *data.File) bool {
				return file.Stashes[6].Stasher != nil
			})
			s6 := file.Stashes[6]
			assert.Equal(t, "Harry Trotter", s6.Stasher.Name)
			assert.Equal(t, email, s6.Stasher.Email)
			s6Key = s6.StashKey
		})

		g.It("should show link to location page", func() {
			link := page.GetByTestId("link-location")
			err := link.Click()
			assert.NoError(t, err)
		})

		g.It("should check URL", func() {
			AwaitURL(t, page, dateStr+"/location")
		})

		g.It("should go back to stasher page", func() {
			_, err := page.GoBack()
			assert.NoError(t, err)
			AwaitURL(t, page, dateStr+"/stasher")
		})

		g.It("should show saved message", func() {
			AwaitVisible(t, page, "div[data-testid='state-loaded']")
		})

		g.It("should show delete stasher button", func() {
			err := page.GetByTestId("button-delete-stasher").Click()
			assert.NoError(t, err)
		})

		g.It("should have navigated to the home page", func() {
			AwaitURL(t, page, "")
		})

		g.It("should validate the data file has been updated", func() {
			file := lh.AwaitDataFile(func(file *data.File) bool {
				return file.Stashes[6].Stasher == nil
			})
			s6 := file.Stashes[6]
			assert.NotEqual(t, s6Key, s6.StashKey)
		})

		g.It("should check card contains expected text", func() {
			card = page.GetByTestId(dateStr)
			text, err := card.InnerText()
			assert.NoError(t, err)
			assert.Contains(t, text, "Stasher needed")
		})
	})

	g.Context("Set stash location using coordinates", func() {
		const (
			description = "Base of tree at west end of the meadows"
			contents    = "2 tins of Jarl"
		)

		var dateStr string

		g.BeforeAll(func() {
			dateStr = now.AddDate(0, 0, 1).Format(time.DateOnly)
		})

		g.It("Should go to stash location page", func() {
			urlPath := dateStr + "/location?key=" + s4Key
			NavigateTo(t, page, urlPath)

			AwaitVisible(t, page, "input#lat")
			AwaitVisible(t, page, "input#lon")
		})

		g.It("Should fill form", func() {
			fillLocatorInput(t, page.GetByTestId("input-coordinates"), "coordinates", "N55° 56.576' W003° 09.556'")
			FillFormControlInput(t, page, "w3w", "extra.poet.flying")
			SubmitForm(t, page)
		})

		g.It("should validate the data file has been updated", func() {
			file := lh.AwaitDataFile(func(file *data.File) bool {
				return file.Stashes[4].Details.W3W == "extra.poet.flying"
			})
			deets := file.Stashes[4].Details

			exp := data.Details{
				Contents:    contents,
				Description: description,
				Lat:         55.942933,
				Lon:         -3.159267,
				W3W:         "extra.poet.flying",
			}
			assert.Equal(t, exp, *deets)
		})
	})

	g.Context("Access stasher page using link", func() {
		var dateStr string

		g.BeforeAll(func() {
			dateStr = now.AddDate(0, 0, 1).Format(time.DateOnly)
		})

		g.It("Should clear local storage", func() {
			err := page.LocalStorage().Clear()
			assert.NoError(t, err)
		})

		g.It("should go to stasher page via link", func() {
			urlPath := dateStr + "/stasher?key=" + s4Key
			NavigateTo(t, page, urlPath)
		})

		g.It("should show the page loaded state", func() {
			AwaitVisible(t, page, "div[data-testid='state-loaded']")
		})

		g.It("should click link for previous locations", func() {
			AwaitVisibleByTestID(t, page, "link-prev-loc")
			err := page.GetByTestId("link-prev-loc").Click()
			assert.NoError(t, err)
		})

		g.It("should go to the previous location page", func() {
			AwaitURL(t, page, "previous-locations")
			AwaitVisibleByTestID(t, page, "state-loaded")
		})

		g.It("should navigate to home page", func() {
			NavigateTo(t, page, "")
		})

		g.It("should click the card for the date", func() {
			card := page.GetByTestId(dateStr)
			err := card.Click()
			assert.NoError(t, err)
		})

		g.It("should have navigated to the stasher page", func() {
			AwaitURL(t, page, dateStr+"/stasher")
			AwaitVisibleByTestID(t, page, "state-loaded")
		})
	})

	g.Context("Previous stashes map", func() {
		g.It("should navigate to page", func() {
			NavigateTo(t, page, "previous-locations")
		})

		g.It("should show expected page title", func() {
			AwaitVisibleByTestID(t, page, "state-loaded")
		})

		g.It("should display multi stash map", func() {
			AwaitVisibleByTestID(t, page, "multi-stash-map")
		})
	})

	g.Context("make a report about a stash", func() {
		var dateStr string

		g.BeforeAll(func() {
			dateStr = now.AddDate(0, 0, -1).Format(time.DateOnly)
		})

		g.It("should go to stash page", func() {
			urlPath := dateStr
			NavigateTo(t, page, urlPath)
		})

		g.It("should should show no reports", func() {
			AwaitVisibleByTestID(t, page, "reports-loaded")
			AwaitVisibleByTestID(t, page, "reports-none")
		})

		g.It("should click link to make new report", func() {
			err := page.GetByTestId("reports-new").Click()
			assert.NoError(t, err)
			AwaitURL(t, page, dateStr+"/report")
		})

		g.It("should fill form", func() {
			FillFormControlInput(t, page, "name", "JohnO")
			assert.NoError(t, page.GetByTestId("beer-left").Click())
			assert.NoError(t, page.GetByTestId("snacks-left").Click())
			assert.NoError(t, page.GetByTestId("soft-left").Click())
			SubmitForm(t, page)
		})

		g.It("should go to the stash page", func() {
			AwaitURL(t, page, dateStr)
		})

		g.It("should have written report to data file", func() {
			file := lh.AwaitReportFile(dateStr, func(file *report.File) bool {
				return len(file.Reports) == 1
			})

			r0 := file.Reports[0]

			assert.Equal(t, "JohnO", r0.Name)
			assert.True(t, r0.BeerLeft)
			assert.False(t, r0.CiderLeft)
			assert.True(t, r0.SnacksLeft)
			assert.True(t, r0.SoftLeft)
			assert.False(t, r0.OtherLeft)
		})

		g.It("should show 1 report", func() {
			AwaitVisibleByTestID(t, page, "reports-loaded")
			count, err := page.Locator(".stash-report").Count()
			assert.NoError(t, err)
			assert.Equal(t, 1, count)
		})
	})
})
