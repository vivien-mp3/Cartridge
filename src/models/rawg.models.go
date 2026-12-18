package models

import "html/template"

type Game struct {
	Id              int    `json:"id"`
	Slug            string `json:"slug"`
	Name            string `json:"name"`
	Description     template.HTML  `json:"description"`
	Released        string `json:"released"`
	BackgroundImage string `json:"background_image"`
	Platforms       []struct {
		Platform `json:"platform"`
		Released string `json:"released_at"`
	} `json:"platforms"`
}

type Platform struct {
	Id          int  `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Games_Count int    `json:"games_count"`
}

type Games struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []Game `json:"results"`
}