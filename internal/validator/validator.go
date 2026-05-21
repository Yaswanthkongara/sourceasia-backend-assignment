package validator

import (
    "errors"
    "net/url"
)

const MaxURLs = 20
const MaxURLLength = 2048

func ValidateURLs(urls []string) error {
    if len(urls) > MaxURLs {
        return errors.New("too many urls")
    }

    for _, u := range urls {
        if len(u) > MaxURLLength {
            return errors.New("url too long")
        }

        parsed, err := url.ParseRequestURI(u)
        if err != nil {
            return errors.New("invalid url")
        }

        if parsed.Scheme != "http" && parsed.Scheme != "https" {
            return errors.New("invalid url scheme")
        }
    }

    return nil
}
