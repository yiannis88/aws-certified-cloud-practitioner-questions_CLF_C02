package main

import (
	"encoding/json"
    "fmt"
    "html/template"
    "log"
    "math/rand"
    "net/http"
    "time"
    "strings"
    "path/filepath"
    "gopkg.in/yaml.v3"
    "io/ioutil"
)

type Question struct {
    Question 	string   	`yaml:"question"`
    Options  	[]string 	`yaml:"options"`
	Answer     string       `yaml:"answer"`
	AnswerArray []string
	Info        string   	`yaml:"info"`
    DidYouKnow  []string 	`yaml:"did_you_know"`
}

type Quiz struct {
    Questions []Question `yaml:"questions"`
}

type QuestionResponse struct {
    Question
    QuestionNo      int     `json:"question_no"`
    QuestionTotal   int     `json:"question_total"`
}

var quiz Quiz
var questionIndex int

func loadFiles() ([]string, error) {
    configDir := "config"
    files, err := ioutil.ReadDir(configDir)
    if err != nil {
        return nil, fmt.Errorf("error reading config directory: %v", err)
    }

    var fileNames []string
    for _, file := range files {
        if filepath.Ext(file.Name()) == ".yaml" {
            fileNames = append(fileNames, file.Name())
        }
    }
    log.Printf("Files loaded: %v", fileNames)
    return fileNames, nil
}

func loadQuestions(fileName string) error {
    configDir := "config"
    filePath := filepath.Join(configDir, fileName)
    data, err := ioutil.ReadFile(filePath)
    if err != nil {
        return fmt.Errorf("error reading file %s: %v", fileName, err)
    }

    err = yaml.Unmarshal(data, &quiz)
    if err != nil {
        return fmt.Errorf("error unmarshalling file %s: %v", fileName, err)
    }

    // Process Answer field to split by '##' if present
	for i := range quiz.Questions {
		answer := quiz.Questions[i].Answer
		if strings.Contains(answer, "##") {
			quiz.Questions[i].AnswerArray = strings.Split(answer, "##")
		} else {
			quiz.Questions[i].AnswerArray = []string{answer}
		}
	}
    log.Printf("Loaded %d questions from file %s", len(quiz.Questions), fileName)
    return nil
}

func shuffleQuestions() {
    rand.Seed(time.Now().UnixNano())
    rand.Shuffle(len(quiz.Questions), func(i, j int) {
        quiz.Questions[i], quiz.Questions[j] = quiz.Questions[j], quiz.Questions[i]
    })
}

func shuffleOptions() {
	for i := range quiz.Questions {
		rand.Shuffle(len(quiz.Questions[i].Options), func(j, k int) {
			quiz.Questions[i].Options[j], quiz.Questions[i].Options[k] = quiz.Questions[i].Options[k], quiz.Questions[i].Options[j]
		})
	}
}

//******************* HANDLERS ***********************//
func handleGetFiles(w http.ResponseWriter, r *http.Request) {
    fileNames, err := loadFiles()
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to load files: %v", err), http.StatusInternalServerError)
        log.Printf("Failed to load files: %v", err)
        return
    }

    // Send file names as plain text response
    w.Header().Set("Content-Type", "text/plain")
    for _, fileName := range fileNames {
        fmt.Fprintf(w, "%s\n", fileName)
    }
}

func handleQuiz(w http.ResponseWriter, r *http.Request) {
    log.Println("Handling /quiz request...")
    // Parse selected file name from query parameters
    file := r.URL.Query().Get("file")
    if file == "" {
        http.Error(w, "Exam file not specified", http.StatusBadRequest)
        log.Println("Exam file not specified")
        return
    }
    log.Println("Selected exam file:", file)
    // Load questions from the selected YAML file
    err := loadQuestions(file)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to load questions: %v", err), http.StatusInternalServerError)
        log.Printf("Failed to load questions from %s: %v", file, err)
        return
    }

    // Shuffle questions & options for randomization
    shuffleQuestions()
    shuffleOptions()

	// Create response
    questionIndex = 0
	response := QuestionResponse{
		Question:      quiz.Questions[0],
		QuestionNo:    1,
		QuestionTotal: len(quiz.Questions),
	}

    // Render quiz.html template with the first question
    tmpl := template.Must(template.ParseFiles("quiz.html"))
    err = tmpl.Execute(w, response)
    if err != nil {
        http.Error(w, fmt.Sprintf("Failed to render quiz.html: %v", err), http.StatusInternalServerError)
        log.Printf("Failed to render quiz.html: %v", err)
        return
    }
    log.Println("Quiz started with questions from ", file)
}


func handleNextQuestion(w http.ResponseWriter, r *http.Request) {
    if questionIndex < len(quiz.Questions) {
        response := QuestionResponse{
            Question:      quiz.Questions[questionIndex],
            QuestionNo:    questionIndex+1,
            QuestionTotal: len(quiz.Questions),
        }
        questionIndex++
        log.Println("Question: ", questionIndex, " out of ", len(quiz.Questions))
        json.NewEncoder(w).Encode(response)
    } else {
        // No more questions to send
        json.NewEncoder(w).Encode(struct{ Question string }{Question: ""})
    }
}

func main() {
    log.Println("MAIN launched")
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        http.ServeFile(w, r, "index.html")
    })

    http.HandleFunc("/quiz", handleQuiz)
    http.HandleFunc("/get-files", handleGetFiles)
	http.HandleFunc("/next-question", handleNextQuestion)
    fmt.Println("Starting server at :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
