# commandAGI Go SDK

Official Go SDK for [commandAGI](https://commandagi.com) - Command the AGI with taste.

## Installation

```bash
go get github.com/commandAGI/commandagi-go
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
		Name: "my-taste-profile",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Evaluate content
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
// Create a client
client, err := commandagi.NewClient(commandagi.Config{
	APIKey:  "cagi_xxx...",       // Required
	BaseURL: "https://api.commandagi.com", // Optional
	Timeout: 30 * time.Second,    // Optional
})
```

### Profiles

```go
// Create a profile
profile, err := client.CreateProfile(commandagi.ProfileCreateParams{
	Name:        "profile-name",
	Description: "Optional description",
})

// Get a profile
profile, err := client.GetProfile("profile_id")

// Update a profile
profile, err := client.UpdateProfile("profile_id", commandagi.ProfileUpdateParams{
	Name: "new-name",
})

// Delete a profile
err := client.DeleteProfile("profile_id")

// List all profiles
profiles, err := client.ListProfiles()

// Evaluate content
result, err := client.Eval("profile_id", commandagi.EvalParams{
	FrameURL:   "https://example.com/image.jpg",
	Dimensions: []string{"composition", "color"}, // optional
})
```

## License

MIT
