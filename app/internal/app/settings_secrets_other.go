//go:build !ios

package app

func loadSecrets(*settings) {}

func saveSecrets(settings) {}

func stripSecrets(*settings) {}
