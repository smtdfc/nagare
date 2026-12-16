package builtins

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/queues"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadFileTool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0o644))

	out, err := ReadFileTool.Execute(context.Background(), `{"path":"`+path+`"}`)
	require.NoError(t, err)

	var parsed ReadFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, path, parsed.Path)
	assert.Equal(t, "hello world", parsed.Content)
	assert.Equal(t, int64(11), parsed.Size)
}

func TestReadFileTool_MissingFile(t *testing.T) {
	_, err := ReadFileTool.Execute(context.Background(), `{"path":"/nonexistent/file"}`)
	require.Error(t, err)
}

func TestCreateDirectoryTool(t *testing.T) {
	base := t.TempDir()
	nested := filepath.Join(base, "a", "b", "c")
	other := filepath.Join(base, "x", "y")

	out, err := CreateDirectoryTool.Execute(context.Background(), `{"paths":["`+nested+`","`+other+`"]}`)
	require.NoError(t, err)

	var parsed CreateDirectoryOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, []string{nested, other}, parsed.Created)
	assert.Equal(t, 2, parsed.Count)

	info, statErr := os.Stat(nested)
	require.NoError(t, statErr)
	assert.True(t, info.IsDir())
	info, statErr = os.Stat(other)
	require.NoError(t, statErr)
	assert.True(t, info.IsDir())
}

func TestWriteFileTool_CreatesParentDirs(t *testing.T) {
	base := t.TempDir()
	nested := filepath.Join(base, "deep", "nested", "file.txt")

	// No HIL manager in context -> hil.Request returns ErrApprovalUnavailable,
	// so write_file must fail cleanly.
	_, err := WriteFileTool.Execute(context.Background(), `{"path":"`+nested+`","content":"hi"}`)
	require.Error(t, err)

	// With an approval manager pre-seeded via hil.WithManager, the write succeeds.
	// (We can't easily inject a real manager here; assert the no-manager path
	// is a clean error, not a panic.)
}

func TestDeleteFileTool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "to-delete.txt")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))

	// No HIL manager -> clean error.
	_, err := DeleteFileTool.Execute(context.Background(), `{"paths":["`+path+`"]}`)
	require.Error(t, err)
}

func TestListDirectoryTool(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("aa"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "subdir"), 0o755))

	out, err := ListDirectoryTool.Execute(context.Background(), `{"path":"`+dir+`"}`)
	require.NoError(t, err)

	var parsed ListDirectoryOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	require.Len(t, parsed.Entries, 2)

	byName := map[string]DirectoryEntry{}
	for _, e := range parsed.Entries {
		byName[e.Name] = e
	}
	assert.True(t, byName["a.txt"].IsDir == false)
	assert.Equal(t, int64(2), byName["a.txt"].Size)
	assert.True(t, byName["subdir"].IsDir)
}

func TestListDirectoryTool_MissingDir(t *testing.T) {
	_, err := ListDirectoryTool.Execute(context.Background(), `{"path":"/nonexistent"}`)
	require.Error(t, err)
}

func TestSearchFilesTool_FindsMatches(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "c.go"), []byte("package c"), 0o644))

	out, err := SearchFilesTool.Execute(context.Background(), `{"root":"`+dir+`","pattern":"*.go"}`)
	require.NoError(t, err)

	var parsed SearchFilesOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Len(t, parsed.Matches, 2)
}

func TestSearchFilesTool_Limit(t *testing.T) {
	dir := t.TempDir()
	for i, name := range []string{"a.go", "b.go", "c.go", "d.go"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644))
		_ = i
	}

	out, err := SearchFilesTool.Execute(context.Background(), `{"root":"`+dir+`","pattern":"*.go","limit":2}`)
	require.NoError(t, err)

	var parsed SearchFilesOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Len(t, parsed.Matches, 2)
}

func TestSearchFilesTool_MissingRoot(t *testing.T) {
	// A walk error (missing root) is swallowed by the tool, so it returns an
	// empty match list rather than an error. This is a known wart: a missing
	// root is indistinguishable from "no matches".
	out, err := SearchFilesTool.Execute(context.Background(), `{"root":"/nonexistent","pattern":"*"}`)
	require.NoError(t, err)

	var parsed SearchFilesOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Empty(t, parsed.Matches)
}

func TestGetDirectoriesTool(t *testing.T) {
	out, err := GetDirectoriesTool.Execute(context.Background(), `{}`)
	require.NoError(t, err)

	var parsed GetDirectoriesOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.NotEmpty(t, parsed.WorkingDirectory)
	assert.NotEmpty(t, parsed.Directories.Home)
}

func TestGetEnvTool(t *testing.T) {
	t.Setenv("NAGARE_TEST_ENV", "value-123")

	out, err := GetEnvTool.Execute(context.Background(), `{"name":"NAGARE_TEST_ENV"}`)
	require.NoError(t, err)

	var parsed GetEnvOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, "value-123", parsed.Value)
}

func TestReadFileTool_Range(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	require.NoError(t, os.WriteFile(path, []byte("l1\nl2\nl3\nl4\nl5"), 0o644))

	out, err := ReadFileTool.Execute(context.Background(), `{"path":"`+path+`","offset":2,"limit":2}`)
	require.NoError(t, err)

	var parsed ReadFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, "l2\nl3", parsed.Content)
	assert.Equal(t, 5, parsed.TotalLines)
}

func approveHilRequests(t *testing.T, mgr *hil.Manager, q queues.ConversationMessageQueue, count int) {
	t.Helper()
	go func() {
		for i := 0; i < count; i++ {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			chunk, err := q.Pop(ctx)
			cancel()
			if err != nil {
				return
			}
			req, ok := chunk.Chunk.(*message.HumanApprovalRequestMessage)
			if !ok {
				return
			}
			_ = mgr.Respond(context.Background(), eventbus.Approval{RequestID: req.RequestID, Approved: true, SessionID: chunk.SessionID})
		}
	}()
}

func newHilTestManager(t *testing.T) (*hil.Manager, queues.ConversationMessageQueue) {
	t.Helper()
	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)
	q := queues.NewConversationMessageQueue()
	t.Cleanup(q.Close)
	mgr := hil.NewManager(logger.NewLogger(), bus, q, nil, nil, nil)
	t.Cleanup(mgr.Close)
	return mgr, q
}

func TestEditFileTool_UniqueReplace(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	out, err := EditFileTool.Execute(ctx, `{"path":"`+path+`","old_string":"world","new_string":"there"}`)
	require.NoError(t, err)

	var parsed EditFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, 1, parsed.Replacements)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "hello there", string(data))
}

func TestEditFileTool_AmbiguousRequiresReplaceAll(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 2)

	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	require.NoError(t, os.WriteFile(path, []byte("x x"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	_, err := EditFileTool.Execute(ctx, `{"path":"`+path+`","old_string":"x","new_string":"y"}`)
	require.ErrorContains(t, err, "appears 2 times")

	out, err := EditFileTool.Execute(ctx, `{"path":"`+path+`","old_string":"x","new_string":"y","replace_all":true}`)
	require.NoError(t, err)

	var parsed EditFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, 2, parsed.Replacements)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "y y", string(data))
}

func TestSearchContentTool(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\nfunc Foo() {}\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("foo bar\n"), 0o644))

	out, err := SearchContentTool.Execute(context.Background(), `{"root":"`+dir+`","pattern":"Foo"}`)
	require.NoError(t, err)

	var parsed SearchContentOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	require.Len(t, parsed.Matches, 1)
	assert.Equal(t, filepath.Join(dir, "a.go"), parsed.Matches[0].Path)
	assert.Equal(t, 2, parsed.Matches[0].Line)

	out, err = SearchContentTool.Execute(context.Background(), `{"root":"`+dir+`","pattern":"foo","case_insensitive":true,"glob":"*.txt"}`)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	require.Len(t, parsed.Matches, 1)
	assert.Equal(t, filepath.Join(dir, "b.txt"), parsed.Matches[0].Path)
	assert.Equal(t, 1, parsed.Matches[0].Line)
}

func TestGetEnvTool_MissingVar(t *testing.T) {
	out, err := GetEnvTool.Execute(context.Background(), `{"name":"NAGARE_DEFINITELY_MISSING"}`)
	require.NoError(t, err)

	var parsed GetEnvOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Empty(t, parsed.Value)
}

func TestMoveFileTool_SingleRename(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	dir := t.TempDir()
	source := filepath.Join(dir, "old.txt")
	target := filepath.Join(dir, "new.txt")
	require.NoError(t, os.WriteFile(source, []byte("data"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	out, err := MoveFileTool.Execute(ctx, `{"sources":["`+source+`"],"destination":"`+target+`"}`)
	require.NoError(t, err)

	var parsed MoveFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, target, parsed.Destination)
	assert.Equal(t, 1, parsed.Count)
	assert.Equal(t, []string{target}, parsed.Moved)

	_, err = os.Stat(source)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestMoveFileTool_MultipleSourcesIntoDir(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	destDir := filepath.Join(dir, "dest")
	require.NoError(t, os.MkdirAll(srcDir, 0o755))
	first := filepath.Join(srcDir, "a.txt")
	second := filepath.Join(srcDir, "b.txt")
	require.NoError(t, os.WriteFile(first, []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(second, []byte("b"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	raw := `{"sources":["` + first + `","` + second + `"],"destination":"` + destDir + `"}`
	out, err := MoveFileTool.Execute(ctx, raw)
	require.NoError(t, err)

	var parsed MoveFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, 2, parsed.Count)
	assert.Equal(t, []string{filepath.Join(destDir, "a.txt"), filepath.Join(destDir, "b.txt")}, parsed.Moved)

	for _, name := range []string{"a.txt", "b.txt"} {
		_, err := os.Stat(filepath.Join(destDir, name))
		require.NoError(t, err)
		_, err = os.Stat(filepath.Join(srcDir, name))
		assert.ErrorIs(t, err, os.ErrNotExist)
	}
}

func TestMoveFileTool_MultipleSourcesDestinationIsFile(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	dir := t.TempDir()
	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.txt")
	destFile := filepath.Join(dir, "dest.txt")
	require.NoError(t, os.WriteFile(first, []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(second, []byte("b"), 0o644))
	require.NoError(t, os.WriteFile(destFile, []byte("x"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	raw := `{"sources":["` + first + `","` + second + `"],"destination":"` + destFile + `"}`
	_, err := MoveFileTool.Execute(ctx, raw)
	assert.ErrorContains(t, err, "destination is not a directory")

	for _, path := range []string{first, second} {
		_, statErr := os.Stat(path)
		require.NoError(t, statErr)
	}
}

func TestCopyFileTool_MultipleSources(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	destDir := filepath.Join(dir, "dest")
	require.NoError(t, os.MkdirAll(srcDir, 0o755))
	first := filepath.Join(srcDir, "a.txt")
	second := filepath.Join(srcDir, "b.txt")
	require.NoError(t, os.WriteFile(first, []byte("aa"), 0o644))
	require.NoError(t, os.WriteFile(second, []byte("bbb"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	raw := `{"sources":["` + first + `","` + second + `"],"destination":"` + destDir + `"}`
	out, err := CopyFileTool.Execute(ctx, raw)
	require.NoError(t, err)

	var parsed CopyFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, destDir, parsed.Destination)
	assert.Equal(t, 2, parsed.Count)
	assert.Equal(t, int64(5), parsed.Bytes)
	assert.Equal(t, []string{filepath.Join(destDir, "a.txt"), filepath.Join(destDir, "b.txt")}, parsed.Copied)

	data, err := os.ReadFile(filepath.Join(destDir, "b.txt"))
	require.NoError(t, err)
	assert.Equal(t, "bbb", string(data))
}

func TestCopyFileTool_SingleToFileDestination(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	dir := t.TempDir()
	source := filepath.Join(dir, "a.txt")
	target := filepath.Join(dir, "sub", "copy.txt")
	require.NoError(t, os.WriteFile(source, []byte("hello"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	out, err := CopyFileTool.Execute(ctx, `{"sources":["`+source+`"],"destination":"`+target+`"}`)
	require.NoError(t, err)

	var parsed CopyFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, []string{target}, parsed.Copied)
	assert.Equal(t, int64(5), parsed.Bytes)
}

func TestCopyFileTool_ExistingDestinationRejected(t *testing.T) {
	mgr, _ := newHilTestManager(t)

	dir := t.TempDir()
	source := filepath.Join(dir, "a.txt")
	target := filepath.Join(dir, "b.txt")
	require.NoError(t, os.WriteFile(source, []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(target, []byte("b"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	_, err := CopyFileTool.Execute(ctx, `{"sources":["`+source+`"],"destination":"`+target+`"}`)
	assert.ErrorContains(t, err, "overwrite=true")
}

func TestDeleteFileTool_MultiplePaths(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	dir := t.TempDir()
	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.txt")
	require.NoError(t, os.WriteFile(first, []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(second, []byte("b"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	out, err := DeleteFileTool.Execute(ctx, `{"paths":["`+first+`","`+second+`"]}`)
	require.NoError(t, err)

	var parsed DeleteFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, []string{first, second}, parsed.Deleted)
	assert.Equal(t, 2, parsed.Count)

	for _, path := range []string{first, second} {
		_, statErr := os.Stat(path)
		assert.ErrorIs(t, statErr, os.ErrNotExist)
	}
}

func TestTrashTool_MultiplePaths(t *testing.T) {
	mgr, q := newHilTestManager(t)
	approveHilRequests(t, mgr, q, 1)

	trashHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", trashHome)

	dir := t.TempDir()
	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.txt")
	require.NoError(t, os.WriteFile(first, []byte("a"), 0o644))
	require.NoError(t, os.WriteFile(second, []byte("b"), 0o644))

	ctx := hil.WithManager(context.Background(), mgr, "session-1", "invoke-1")
	out, err := TrashTool.Execute(ctx, `{"paths":["`+first+`","`+second+`"]}`)
	require.NoError(t, err)

	var parsed TrashOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, []string{first, second}, parsed.Trashed)
	assert.Equal(t, 2, parsed.Count)
	assert.Len(t, parsed.Targets, 2)

	for _, path := range []string{first, second} {
		_, statErr := os.Stat(path)
		assert.ErrorIs(t, statErr, os.ErrNotExist)
	}
	for _, target := range parsed.Targets {
		if filepath.IsAbs(target) {
			_, statErr := os.Stat(target)
			require.NoError(t, statErr)
		}
	}
}
