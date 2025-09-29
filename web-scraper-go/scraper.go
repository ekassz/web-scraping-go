package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"

	"github.com/gocolly/colly" //colly import
)

// in go structs are like classes in other languages -> used to collect data
type Scraper struct {
	Url, Image, Name, Price string
}

func main() {
	var products []Scraper // slice of Scraper structs

	// Colly Scraping

	c := colly.NewCollector(
		colly.AllowedDomains("www.scrapingcourse.com"),
	)
	// called before making a request
	c.OnRequest(func(r *colly.Request) { // this means c is under colly.Collector type
		fmt.Println("Visiting: ", r.URL)
	})
	// triggered when the scraper has an error
	c.OnError(func(_ *colly.Response, err error) {
		fmt.Println("Something went wrong: ", err)
	})
	// triggered when the scraper gets a response
	c.OnResponse(func(r *colly.Response) {
		fmt.Println("Response received: ", r.Request.URL)
	})
	// triggered when an CSS selector is matched
	c.OnHTML("li.product", func(e *colly.HTMLElement) {
		// li targets all list items, .product narrows the search to only <li> tags that also have the css class product
		product := Scraper{}

		// scrape the data
		product.Url = e.ChildAttr("a", "href") // get the href attribute of the <a> tag
		product.Image = e.ChildAttr("img", "src")
		product.Name = e.ChildText(".product-name")
		product.Price = e.ChildText(".price")
		// append the product to the products slice
		products = append(products, product)

	})
	// triggered when the scraper finishes
	c.OnScraped(func(r *colly.Response) {
		// make the csv file
		file, err := os.Create("products.csv")
		if err != nil {
			log.Fatalln("Could not create file", err)
		}
		defer file.Close()
		writer := csv.NewWriter(file)

		// write the headers to the csv file
		headers := []string{
			"Url",
			"Image",
			"Name",
			"Price",
		}
		writer.Write(headers)

		// write the products to the csv file
		for _, product := range products {
			// convert a product to an array of strings
			record := []string{
				product.Url,
				product.Image,
				product.Name,
				product.Price,
			}
			writer.Write(record)
		}
		defer writer.Flush()
		// flush the writer to ensure all data is written to the file
	})

	// Start the scraping -> visit the URL
	c.Visit("https://www.scrapingcourse.com/ecommerce")
}
