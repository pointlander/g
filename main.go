// Copyright 2026 The G Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"compress/bzip2"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
)

//go:embed books/*
var Books embed.FS

// Book is a book
type Book struct {
	Name string
	Text []byte
}

// LoadBooks loads books
func LoadBooks() []Book {
	books := []Book{
		{Name: "10.txt.utf-8.bz2"},
		//{Name: "11.txt.utf-8.bz2"},
		//{Name: "43.txt.utf-8.bz2"},
		{Name: "pg74.txt.bz2"},
		{Name: "76.txt.utf-8.bz2"},
		{Name: "84.txt.utf-8.bz2"},
		{Name: "100.txt.utf-8.bz2"},
		//{Name: "145.txt.utf-8.bz2"},
		//{Name: "768.txt.utf-8.bz2"},
		//{Name: "1260.txt.utf-8.bz2"},
		//{Name: "1342.txt.utf-8.bz2"},
		{Name: "1837.txt.utf-8.bz2"},
		//{Name: "2641.txt.utf-8.bz2"},
		{Name: "2701.txt.utf-8.bz2"},
		{Name: "3176.txt.utf-8.bz2"},
		//{Name: "37106.txt.utf-8.bz2"},
		//{Name: "64317.txt.utf-8.bz2"},
		//{Name: "67979.txt.utf-8.bz2"},
	}
	load := func(book string) []byte {
		file, err := Books.Open(book)
		if err != nil {
			panic(err)
		}
		defer file.Close()
		breader := bzip2.NewReader(file)
		data, err := io.ReadAll(breader)
		if err != nil {
			panic(err)
		}
		return data
	}
	for i := range books {
		books[i].Text = load(fmt.Sprintf("books/%s", books[i].Name))
	}
	return books
}

// Rand is a set of random numbers
type Rand struct {
	Type   string `json:"type"`
	Length int    `json:"length"`
	Data   []int  `json:"data"`
}

// Markov is the markov state
type Markov [4]byte

var (
	// FlagPrompt the prompt to use
	FlagPrompt = flag.String("prompt", "God?", "the prompt to use")
)

func main() {
	flag.Parse()

	books := LoadBooks()
	bible := books[0]

	model := make(map[Markov][]uint32)
	var state Markov
	for _, symbol := range bible.Text {
		histogram := model[state]
		if histogram == nil {
			histogram = make([]uint32, 256)
		}
		histogram[symbol]++
		model[state] = histogram
		for i, next := range state {
			symbol, state[i] = next, symbol
		}
	}
	response, err := http.Get("https://qrng.anu.edu.au/API/jsonI.php?length=1024&type=uint16")
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	var r Rand
	err = json.NewDecoder(response.Body).Decode(&r)
	if err != nil {
		panic(err)
	}
	fmt.Println(r)

	context := []byte(*FlagPrompt)
	state = Markov{}
	for _, symbol := range context {
		for i, next := range state {
			symbol, state[i] = next, symbol
		}
	}
	for _, data := range r.Data {
		histogram := model[state]
		sum := 0.0
		for _, value := range histogram {
			sum += float64(value)
		}
		total, selected := 0.0, float64(data)/65535
		for i, value := range histogram {
			total += float64(value) / sum
			if selected < total {
				symbol := byte(i)
				for i, next := range state {
					symbol, state[i] = next, symbol
				}
				context = append(context, symbol)
				break
			}
		}
	}
	fmt.Println(string(context))
}
