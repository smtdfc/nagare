package builtins

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	security "github.com/nagare-agent/nagare/v2/pkgs/security"
	system "github.com/nagare-agent/nagare/v2/pkgs/system"
)

type HashInput struct {
	Path      string `json:"path" jsonschema_description:"File to hash; mutually exclusive with content"`
	Content   string `json:"content" jsonschema_description:"Inline text to hash; mutually exclusive with path"`
	Algorithm string `json:"algorithm" jsonschema_description:"Hash algorithm: sha256 (default), sha1 or md5"`
}

type HashOutput struct {
	Algorithm string `json:"algorithm"`
	Hex       string `json:"hex"`
	Source    string `json:"source"`
	Bytes     int64  `json:"bytes"`
}

var HashTool = DefineTool(
	"hash_file",
	"Computes a sha256, sha1 or md5 digest of a file or inline content",
	func(_ context.Context, input *HashInput) (HashOutput, error) {
		if input.Path == "" && input.Content == "" {
			return HashOutput{}, fmt.Errorf("either path or content is required")
		}
		if input.Path != "" && input.Content != "" {
			return HashOutput{}, fmt.Errorf("provide either path or content, not both")
		}

		algorithm, err := security.ParseDigestAlgorithm(input.Algorithm)
		if err != nil {
			return HashOutput{}, err
		}

		if input.Content != "" {
			hexDigest, size, err := algorithm.Digest(strings.NewReader(input.Content))
			if err != nil {
				return HashOutput{}, err
			}
			return HashOutput{Algorithm: string(algorithm), Hex: hexDigest, Source: "content", Bytes: size}, nil
		}

		path, err := system.ResolveFilePath(input.Path)
		if err != nil {
			return HashOutput{}, err
		}
		info, err := os.Stat(path)
		if err != nil {
			return HashOutput{}, fmt.Errorf("file does not exist: %w", err)
		}
		if info.IsDir() {
			return HashOutput{}, fmt.Errorf("path is a directory; only files can be hashed")
		}

		file, err := os.Open(path)
		if err != nil {
			return HashOutput{}, err
		}
		defer func() { _ = file.Close() }()

		hexDigest, size, err := algorithm.Digest(file)
		if err != nil {
			return HashOutput{}, err
		}
		return HashOutput{Algorithm: string(algorithm), Hex: hexDigest, Source: path, Bytes: size}, nil
	},
	[]base.ToolCategory{base.FsRead},
)
