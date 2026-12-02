package fetcher

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func Fetch(year, day int) (string, error) {
	godotenv.Load("../.env")

	req, err := http.NewRequest("GET",
		fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day), nil)
	if err != nil {
		return "", err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: os.Getenv("AOC_SESSION")})
	req.Header.Set("User-Agent", "github.com/Marcel-ICMC/advent-of-code")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fetch failed: %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}
