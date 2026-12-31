//go:build !(windows && (amd64 || arm64)) && !darwin && !(linux && !android && !openharmony && (amd64 || arm64 || loong64)) && !js && !android && !openharmony

package text

func newEngine() engine { return &stubEngine{} }
