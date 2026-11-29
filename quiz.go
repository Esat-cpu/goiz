package main

import "time"

type Quiz struct {
	ID        int
	Title     string
	Questions []Question
}

type QuizInfo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func defaultQuizzes() []Quiz {
	return []Quiz{
		{
			ID:    1,
			Title: "Matematik",
			Questions: []Question{
				{
					ID:            1,
					Text:          "2'nin 10. kuvveti kaçtır?",
					Options:       []string{"512", "1000", "1024", "2048"},
					CorrectOption: 2,
					Duration:      15 * time.Second,
				},
				{
					ID:            2,
					Text:          "Hangisi asal sayı değildir?",
					Options:       []string{"29", "39", "41", "47"},
					CorrectOption: 1,
					Duration:      20 * time.Second,
				},
				{
					ID:            3,
					Text:          "Bir düzgün altıgenin iç açıları toplamı kaç derecedir?",
					Options:       []string{"360", "540", "600", "720"},
					CorrectOption: 3,
					Duration:      25 * time.Second,
				},
				{
					ID:            4,
					Text:          "Bir sayının %20'si 30 ise sayının kendisi kaçtır?",
					Options:       []string{"150", "120", "180", "200"},
					CorrectOption: 0,
					Duration:      20 * time.Second,
				},
				{
					ID:            5,
					Text:          "Fibonacci dizisinde 1, 1, 2, 3, 5, 8, 13 sayılarından sonra hangisi gelir?",
					Options:       []string{"18", "20", "21", "26"},
					CorrectOption: 2,
					Duration:      15 * time.Second,
				},
			},
		},
		{
			ID:    2,
			Title: "Programlama Kültürü",
			Questions: []Question{
				{
					ID:            6,
					Text:          "Go programlama dilinin maskotu hangi hayvandır?",
					Options:       []string{"Penguen", "Gopher", "Yengeç", "Tilki"},
					CorrectOption: 1,
					Duration:      15 * time.Second,
				},
				{
					ID:            7,
					Text:          "Python programlama dili adını nereden almıştır?",
					Options:       []string{"Bir yılan türü", "Bir matematikçi", "Bir mitolojik karakter", "Monty Python"},
					CorrectOption: 3,
					Duration:      15 * time.Second,
				},
				{
					ID:            8,
					Text:          "Ferris adlı yengeç maskotu hangi programlama diliyle ilişkilidir?",
					Options:       []string{"Rust", "Swift", "Kotlin", "Ruby"},
					CorrectOption: 0,
					Duration:      15 * time.Second,
				},
				{
					ID:            9,
					Text:          "C programlama dilini kim geliştirmiştir?",
					Options:       []string{"Ken Thompson", "Linus Torvalds", "Dennis Ritchie", "James Gosling"},
					CorrectOption: 2,
					Duration:      15 * time.Second,
				},
				{
					ID:            10,
					Text:          "Hangi programlama dilinin logosunda kahve fincanı bulunur?",
					Options:       []string{"C#", "Java", "Perl", "Lua"},
					CorrectOption: 1,
					Duration:      10 * time.Second,
				},
			},
		},
	}
}
