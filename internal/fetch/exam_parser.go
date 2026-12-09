package fetch

import (
	"io"
	"strings"

	"examtopics-downloader/internal/models"
	"github.com/PuerkitoBio/goquery"
)

// ParseExamHTML extracts question data from locally saved exam HTML.
func ParseExamHTML(reader io.Reader) ([]models.QuestionData, error) {
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, err
	}

	var questions []models.QuestionData

	doc.Find(".exam-question-card").Each(func(i int, card *goquery.Selection) {
		body := card.Find(".question-body").First()

		questionID, _ := body.Attr("data-id")
		questionText := strings.TrimSpace(
			body.Find("p.card-text").First().Text(),
		)

		var choices []string
		body.Find(".question-choices-container li").Each(
			func(j int, choice *goquery.Selection) {
				choices = append(choices,
					strings.TrimSpace(choice.Text()))
			},
		)

		var images []string
		body.Find("p.card-text img").Each(
			func(j int, img *goquery.Selection) {
				if src, ok := img.Attr("src"); ok {
					images = append(images, src)
				}
			},
		)

		questions = append(questions, models.QuestionData{
			Title:        strings.TrimSpace(card.Find(".card-header strong").First().Text()),
			Header:       questionText,
			Content:      strings.Join(images, "\n"),
			Questions:    choices,
			Answer:       strings.TrimSpace(body.Find(".question-answer").Text()),
			QuestionLink: questionID,
		})
	})

	return questions, nil
}
