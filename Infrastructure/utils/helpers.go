package utils

import (
	"crypto/rand"
	"net/url"
)

func IsValidURL(originalURL string) bool {
	_, err := url.ParseRequestURI(originalURL) //valid url if illegal chars or incorrect formating
	if err != nil {
		return false
	}

	// a url has Scheme(http part), Host(domainname part), Path etc
	u, err := url.Parse(originalURL) // breakdown to url components
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	return true
}

const shortCodeChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const shortCodeLength = 5

func GenerateShortCode() (string, error) {
	buffer := make([]byte, shortCodeLength) // buffer = [0,0,0,0,0]
	_, err := rand.Read(buffer)
	if err != nil {
		return "", err
	}

	for i := 0; i < shortCodeLength; i++ {
		buffer[i] = shortCodeChars[int(buffer[i])%len(shortCodeChars)]
	}

	return string(buffer), nil
}
