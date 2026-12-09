package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"examtopics-downloader/internal/fetch"
	"examtopics-downloader/internal/utils"
)

func main() {
	provider := flag.String("p", "google", "Name of the exam provider (default -> google)")
	grepStr := flag.String("s", "", "String to grep for in discussion links")
	outputPath := flag.String("o", "examtopics_output.md", "Optional path of the file where the data will be outputted")
	fileType := flag.String("type", "md", "Optionally include file type (default -> .md)")
	commentBool := flag.Bool("c", false, "Optionally include all the comment/discussion text")
	examsFlag := flag.Bool("exams", false, "Optionally show all the possible exams for your selected provider and exit")
	saveUrls := flag.Bool("save-links", false, "Optional argument to save unique links to questions")
	noCache := flag.Bool("no-cache", false, "Optional argument, set to disable looking through cached data on github")
	cacheOnly := flag.Bool("cache-only", false, "Only use GitHub cached data; do not scrape ExamTopics")
	token := flag.String("t", "", "Optional argument to make cached requests faster to gh api")
	localHTML := flag.String("local-html", "", "Parse a locally saved HTML file")
	flag.Parse()

	if *localHTML != "" {
		file, err := os.Open(*localHTML)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()

		questions, err := fetch.ParseExamHTML(file)
		if err != nil {
			log.Fatal(err)
		}

		if len(questions) == 0 {
			log.Fatal("No questions found in the HTML file")
		}

		var output strings.Builder

		for _, q := range questions {
			fmt.Fprintf(&output, "## %s\n\n", q.Title)
			fmt.Fprintf(&output, "%s\n\n", q.Header)

			for _, choice := range q.Questions {
				fmt.Fprintf(&output, "- %s\n", choice)
			}

			if q.Content != "" {
				fmt.Fprintf(&output, "\nImages:\n%s\n", q.Content)
			}

			fmt.Fprintf(&output, "\n**Answer:** %s\n\n---\n\n", q.Answer)
		}

		if err := os.WriteFile(*outputPath, []byte(output.String()), 0644); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Successfully exported %d questions to %s\n",
			len(questions), *outputPath)
		return
	}

	if *examsFlag {
		exams := fetch.GetProviderExams(*provider)
		fmt.Printf("Exams for provider '%s'\n\n", *provider)
		for _, exam := range exams {
			fmt.Println(utils.AddToBaseUrl(exam))
		}
		os.Exit(0)
	}

	if *grepStr == "" {
		log.Fatal("Error: Please specify an exam code using -s, for example -s 220-1202")
	}

	if !*noCache {
		links := fetch.GetCachedPages(*provider, *grepStr, *token)
		if len(links) > 0 {
			utils.WriteData(links, *outputPath, *commentBool, *fileType)
			fmt.Printf("Successfully saved cached output to %s (filetype: %s).\n", *outputPath, *fileType)
			os.Exit(0)
		}
	}

	if *cacheOnly {
		log.Printf("No cached questions found for exam %s under provider %s.", *grepStr, *provider)
		log.Fatal("Cache-only mode enabled. Stopping without scraping ExamTopics.")
	}

	fmt.Println("Cached data unavailable. Starting manual scraping.")
	links := fetch.GetAllPages(*provider, *grepStr)

	if *saveUrls {
		utils.SaveLinks("saved-links.txt", links)
	}
	utils.WriteData(links, *outputPath, *commentBool, *fileType)
	fmt.Printf("Successfully saved output to %s (filetype: %s).\n", *outputPath, *fileType)
}
