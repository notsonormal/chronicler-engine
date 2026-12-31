//go:build !chronicler_browser_test

package main

import "github.com/notsonormal/chronicler-engine/internal/bootstrap"

func applyTestDemoOverrides(*bootstrap.Config, func(string) (string, bool)) {}
