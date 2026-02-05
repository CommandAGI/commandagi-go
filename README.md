# commandAGI Go SDK

Official Go SDK for [commandAGI](https://commandagi.com) — Command the AGI with taste.

## Installation

```bash
go get github.com/commandAGI/commandagi-go@main
```

## Quick Start

```go
package main

import (
	"fmt"
	"log"
	"os"

	commandagi "github.com/commandAGI/commandagi-go"
)

func main() {
	client, err := commandagi.NewClient(commandagi.Config{
		APIKey: os.Getenv("COMMANDAGI_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	// Create a profile
	profile, err := client.CreateProfile(commandagi.ProfileCreateParams{
		ProjectID: "your-project-id",
		Name:      "my-taste-profile",
		Seed:      "minimalist design with warm tones",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Evaluate content against the profile
	result, err := client.Eval(profile.ID, commandagi.EvalParams{
		FrameURL: "https://example.com/image.jpg",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Score: %.2f, Confidence: %.2f\n", result.Score, result.Confidence)
}
```

## API Reference

### Client

```go
client, err := commandagi.NewClient(commandagi.Config{
	APIKey:  "cagi_xxx...",                // Required
	BaseURL: "https://commandagi.com",     // Optional (default)
	Timeout: 30 * time.Second,             // Optional (default: 30s)
})
```

### Profiles

```go
// Create a profile
profile, err := client.CreateProfile(commandagi.ProfileCreateParams{
	ProjectID: "project-id",
	Name:      "profile-name",
	Seed:      "optional initial description",
})

// Get a profile (includes constraints, exemplars, comparisons)
profile, err := client.GetProfile("profile-id")

// Update a profile
profile, err := client.UpdateProfile("profile-id", commandagi.ProfileUpdateParams{
	Name: "new-name",
})

// Delete a profile
err := client.DeleteProfile("profile-id")

// List all profiles (optionally filter by project)
profiles, err := client.ListProfiles("")               // all profiles
profiles, err := client.ListProfiles("project-id")     // for specific project

// Evaluate content
result, err := client.Eval("profile-id", commandagi.EvalParams{
	FrameURL: "https://example.com/image.jpg",
})
// result.Score (0-1), result.Confidence (0-1), result.Details

// Export profile (full)
export, err := client.Export("profile-id")

// Export profile (minimal - for inference)
minimal, err := client.ExportMinimal("profile-id")
```

## License

MIT
