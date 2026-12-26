// Command storybook writes the pages Storybook shows for the site's UI
// components: one page per state, from the site's own templates. It is run by
// storybook/.storybook/render.js and is not part of livt.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/boykush/livt/internal/builder"
	"github.com/boykush/livt/internal/i18n"
)

func main() {
	out := flag.String("o", "", "directory to write the pages to")
	lang := flag.String("lang", string(i18n.Default), "language of the site's labels")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "storybook: -o is required")
		os.Exit(2)
	}
	if err := builder.WriteComponentStates(*out, i18n.Lang(*lang)); err != nil {
		fmt.Fprintln(os.Stderr, "storybook:", err)
		os.Exit(1)
	}
}
