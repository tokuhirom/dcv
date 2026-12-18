package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/tokuhirom/dcv/internal/docker"
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}

func TestLogView_Rendering(t *testing.T) {
	tests := []struct {
		name     string
		model    *Model
		height   int
		expected []string
	}{
		{
			name: "displays logs",
			model: &Model{
				logViewModel: LogViewModel{
					logs:       []string{"Line 1", "Line 2", "Line 3"},
					logScrollY: 0,
				},
				width:  100,
				Height: 10,
			},
			height:   10,
			expected: []string{"Line 1", "Line 2", "Line 3"},
		},
		{
			name: "displays empty log message",
			model: &Model{
				logViewModel: LogViewModel{
					logs:       []string{},
					logScrollY: 0,
				},
				width:  100,
				Height: 10,
			},
			height:   10,
			expected: []string{"No logs available"},
		},
		{
			name: "handles scrolling",
			model: &Model{
				logViewModel: LogViewModel{
					logs:       []string{"Line 1", "Line 2", "Line 3", "Line 4", "Line 5"},
					logScrollY: 1,
				},
				width:  100,
				Height: 5,
			},
			height:   5,                                      // Changed from 3 to 5 to allow more lines to be visible
			expected: []string{"Line 2", "Line 3", "Line 4"}, // visibleHeight = 5 - 2 = 3 lines
		},
		{
			name: "shows loading message",
			model: &Model{
				logViewModel: LogViewModel{
					logs: []string{},
				},
				loading: true,
				width:   100,
				Height:  10,
			},
			height:   10,
			expected: []string{"Loading logs..."},
		},
		{
			name: "highlights search matches",
			model: &Model{
				logViewModel: LogViewModel{
					logs:       []string{"This is an error message", "This is info", "Another error here"},
					logScrollY: 0,
					SearchViewModel: SearchViewModel{
						searchText: "error",
					},
				},
				width:  100,
				Height: 10,
			},
			height:   10,
			expected: []string{"error", "info", "error"},
		},
		{
			name: "filters logs when filter is active",
			model: &Model{
				logViewModel: LogViewModel{
					logs:       []string{"Error: something went wrong", "Info: all good", "Error: another issue"},
					logScrollY: 0,
					FilterViewModel: FilterViewModel{
						filterText:   "Error",
						filterMode:   true,
						filteredLogs: []string{"Error: something went wrong", "Error: another issue"},
					},
				},
				width:  100,
				Height: 10,
			},
			height: 10,
			expected: []string{
				"Error: something went wrong",
				"Error: another issue",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.model.logViewModel.render(tt.model, tt.height)
			plain := stripANSI(result)

			for _, expected := range tt.expected {
				assert.Contains(t, plain, expected, "Expected to find '%s' in output", expected)
			}
		})
	}
}

func TestFormatJSONLogLine(t *testing.T) {
	line := "2024-01-02T03:04:05.123456789Z {\"large\":9007199254740993,\"ok\":true}"
	got := formatJSONLogLine(line)

	assert.Contains(t, got, "2024-01-02T03:04:05.123456789Z ")
	assert.Contains(t, got, "\n  \"large\": 9007199254740993,")
	assert.Equal(t, "not json", formatJSONLogLine("not json"))
}

func TestLogJSONFormattingAndFiltering(t *testing.T) {
	model := &Model{
		width:  80,
		Height: 12,
		logViewModel: LogViewModel{
			prettyJSON: true,
			logs:       []string{`{"level":"error","message":"failed"}`, "plain log"},
			FilterViewModel: FilterViewModel{
				filterActive: true,
				filterText:   "message",
				filteredLogs: []string{`{"level":"error","message":"failed"}`},
			},
		},
	}

	displayed := model.logViewModel.displayLogs()
	assert.Len(t, displayed, 1)
	assert.Contains(t, displayed[0], "\n  \"message\": \"failed\"")
	assert.Contains(t, stripANSI(model.logViewModel.render(model, 12)), `"message": "failed"`)
}

func jsonTokenColor(t *testing.T, rendered, token string) string {
	t.Helper()
	pattern := `\x1b\[([0-9;]+)m` + regexp.QuoteMeta(token) + `\x1b\[[0-9;]*m`
	match := regexp.MustCompile(pattern).FindStringSubmatch(rendered)
	if !assert.Len(t, match, 2, "expected colored token %q", token) {
		return ""
	}
	return match[1]
}

func TestLogJSONSyntaxColors(t *testing.T) {
	line := `2026-11-03T13:00:00Z {"message":"hello \"world\"","count":1.2e+3,"active":true,"empty":null,"nested":{"flags":[false,-7]}}`
	for _, pretty := range []bool{false, true} {
		t.Run(fmt.Sprintf("pretty=%t", pretty), func(t *testing.T) {
			model := &Model{
				currentView: LogView,
				width:       160,
				Height:      40,
				logViewModel: LogViewModel{
					logs:             []string{line, `plain {"not":"json"}`, `{"broken":`},
					prettyJSON:       pretty,
					LogReaderManager: LogReaderManager{wrapText: true},
				},
			}
			rendered := model.logViewModel.render(model, 40)
			keyColor := jsonTokenColor(t, rendered, `"message"`)
			stringColor := jsonTokenColor(t, rendered, `"hello \"world\""`)
			numberColor := jsonTokenColor(t, rendered, "1.2e+3")
			literalColor := jsonTokenColor(t, rendered, "true")
			assert.NotEqual(t, keyColor, stringColor)
			assert.NotEqual(t, stringColor, numberColor)
			assert.NotEqual(t, numberColor, literalColor)
			assert.Equal(t, literalColor, jsonTokenColor(t, rendered, "null"))
			assert.Equal(t, literalColor, jsonTokenColor(t, rendered, "false"))
			assert.Equal(t, keyColor, jsonTokenColor(t, rendered, `"flags"`))
			assert.Contains(t, stripANSI(rendered), "2026-11-03T13:00:00Z ")
			if !pretty {
				assert.Contains(t, stripANSI(rendered), line)
			}
			assert.Contains(t, rendered, `  plain {"not":"json"}`+ResetAll)
			assert.Contains(t, rendered, `  {"broken":`+ResetAll)
		})
	}
}

func TestLogJSONColorsWithSearchAndFilter(t *testing.T) {
	line := `{"level":"error","count":42}`
	for _, filter := range []bool{false, true} {
		t.Run(fmt.Sprintf("filter=%t", filter), func(t *testing.T) {
			model := &Model{
				currentView: LogView,
				width:       80,
				Height:      20,
				logViewModel: LogViewModel{
					logs: []string{line},
				},
			}
			highlight := searchCurrentMatchStyle
			if filter {
				model.logViewModel.filterActive = true
				model.logViewModel.filterText = "error"
				model.logViewModel.filteredLogs = []string{line}
				highlight = searchMatchStyle
			} else {
				model.logViewModel.searchText = "error"
				model.logViewModel.PerformLogSearch(model)
			}
			rendered := model.logViewModel.render(model, 20)
			assert.Contains(t, rendered, highlight.Render("error"))
			jsonTokenColor(t, rendered, `"count"`)
			assert.Contains(t, stripANSI(rendered), line)
		})
	}
}

func TestLogJSONColorsAfterHorizontalScroll(t *testing.T) {
	line := `{"message":"0123456789abcdef"}`
	scroll := strings.Index(line, "456789ab")
	model := &Model{
		currentView: LogView,
		width:       10,
		Height:      10,
		logViewModel: LogViewModel{
			logs:       []string{line},
			logScrollX: scroll,
		},
	}
	rendered := model.logViewModel.render(model, 10)
	jsonTokenColor(t, rendered, "456789ab")
	assert.Contains(t, stripANSI(rendered), "  456789ab")
}

func TestLogJSONColorsAcrossWrappedRows(t *testing.T) {
	line := `{"message":"0123456789世界🌍"}`
	model := &Model{
		currentView: LogView,
		width:       10,
		Height:      20,
		logViewModel: LogViewModel{
			logs:             []string{line},
			LogReaderManager: LogReaderManager{wrapText: true},
		},
	}
	rendered := model.logViewModel.render(model, 20)
	jsonTokenColor(t, rendered, "456789世")
	rows := strings.Split(strings.TrimSuffix(stripANSI(rendered), "\n"), "\n")
	var content strings.Builder
	for _, row := range rows {
		assert.True(t, strings.HasPrefix(row, "  "))
		content.WriteString(strings.TrimPrefix(row, "  "))
	}
	assert.Equal(t, line, content.String())
}

func TestLogView_WrappedLines(t *testing.T) {
	t.Run("long lines wrap and affect scroll calculations", func(t *testing.T) {
		// Create a long line that wraps to about 3 visual lines at width 80
		// Effective width is 80 - 2 = 78 (accounting for "  " prefix)
		longLine := strings.Repeat("A", 200) // 200 chars = ceil(200/78) = 3 visual lines

		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{
					"Short line 1",
					longLine,
					"Short line 2",
					"Short line 3",
					"Short line 4",
				},
				logScrollY: 0,
			},
			width:  80, // Terminal width
			Height: 10, // Terminal height
		}

		// Available height = 10 - 2 = 8 visual lines
		// "Short line 1" = 1 visual line
		// longLine (200 chars) = ceil(200/78) = 3 visual lines
		// "Short line 2" = 1 visual line
		// "Short line 3" = 1 visual line
		// Total = 6 visual lines, all fit in 8
		// "Short line 4" = 1 visual line (total 7, still fits)

		result := stripANSI(model.logViewModel.render(model, 10))

		assert.Contains(t, result, "Short line 1")
		assert.Contains(t, result, longLine[:50])

		// Test scrolling with wrapped lines
		model.logViewModel.HandleDown(model)
		result = model.logViewModel.render(model, 10)

		// After scrolling down by 1 logical line, "Short line 1" should be gone
		assert.NotContains(t, result, "Short line 1", "First line should be scrolled out")
	})

	t.Run("calculates visible height correctly with wrapped lines", func(t *testing.T) {
		// Create multiple long lines
		longLine1 := strings.Repeat("A", 200) // Will wrap to ~3 lines at width 80
		longLine2 := strings.Repeat("B", 200) // Will wrap to ~3 lines at width 80

		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{
					longLine1,
					longLine2,
					"Short line",
				},
				logScrollY: 0,
			},
			width:  80,
			Height: 10, // 10 - 4 = 6 visible lines
		}

		// With proper wrapping calculation:
		// longLine1 takes ~3 visual lines
		// longLine2 takes ~3 visual lines
		// Total: 6 visual lines
		// "Short line" should not be visible

		result := stripANSI(model.logViewModel.render(model, 10))

		// This will fail with current implementation
		// because it thinks it can show all 3 logical lines in 6 visual lines
		// but actually only 2 logical lines fit due to wrapping
		assert.Contains(t, result, "AAAA") // Part of first long line
		assert.Contains(t, result, "BBBB") // Part of second long line
		// With the bug, "Short line" might incorrectly appear
	})
}

func TestLogView_Navigation(t *testing.T) {
	t.Run("HandleDown moves down one line", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Line 2", "Line 3", "Line 4", "Line 5", "Line 6", "Line 7", "Line 8", "Line 9", "Line 10"},
				logScrollY: 0,
			},
			Height: 8, // visibleHeight = (8-4)-2 = 2, maxScroll = 10 - 2 = 8 (but backward walk: all fit since 10 > 2 → maxScroll = 8-2+1 = 7... let's just check behavior)
		}

		cmd := model.logViewModel.HandleDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 1, model.logViewModel.logScrollY)

		// Test boundary - should not scroll beyond maxScroll
		maxScroll := model.logViewModel.calculateMaxScroll(model)
		model.logViewModel.logScrollY = maxScroll - 1
		cmd = model.logViewModel.HandleDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, maxScroll, model.logViewModel.logScrollY) // Can scroll to maxScroll

		// Should not scroll beyond maxScroll
		cmd = model.logViewModel.HandleDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, maxScroll, model.logViewModel.logScrollY)
	})

	t.Run("HandleUp moves up one line", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Line 2", "Line 3"},
				logScrollY: 2,
			},
			Height: 10,
		}

		cmd := model.logViewModel.HandleUp()
		assert.Nil(t, cmd)
		assert.Equal(t, 1, model.logViewModel.logScrollY)

		// Test boundary
		model.logViewModel.logScrollY = 0
		cmd = model.logViewModel.HandleUp()
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY, "Should not scroll above 0")
	})

	t.Run("HandleGoToBeginning jumps to beginning", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logScrollY: 100,
			},
		}

		cmd := model.logViewModel.HandleGoToBeginning()
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY)
	})

	t.Run("HandleGoToEnd jumps to last line", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Line 2", "Line 3", "Line 4", "Line 5"},
				logScrollY: 0,
			},
			Height: 7, // visibleHeight = (7-4)-2 = 1
		}

		cmd := model.logViewModel.HandleGoToEnd(model)
		assert.Nil(t, cmd)
		// Should position so last line is visible
		maxScroll := model.logViewModel.calculateMaxScroll(model)
		assert.Equal(t, maxScroll, model.logViewModel.logScrollY)
	})

	t.Run("HandlePageDown moves down by page", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Line 2", "Line 3", "Line 4", "Line 5", "Line 6", "Line 7", "Line 8", "Line 9", "Line 10", "Line 11", "Line 12", "Line 13", "Line 14", "Line 15"},
				logScrollY: 0,
			},
			Height: 10, // pageSize = 10-4 = 6, visibleHeight = 6-2 = 4
		}

		maxScroll := model.logViewModel.calculateMaxScroll(model)
		// Page jump = PageSize() - 2 (matching render's visibleHeight)
		pageJump := model.PageSize() - 2

		// First page down
		cmd := model.logViewModel.HandlePageDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, pageJump, model.logViewModel.logScrollY) // Should move down by visible height

		// Keep paging until we hit max
		for model.logViewModel.logScrollY < maxScroll {
			model.logViewModel.HandlePageDown(model)
		}
		assert.Equal(t, maxScroll, model.logViewModel.logScrollY) // Should stop at maxScroll

		// Try to scroll beyond max
		cmd = model.logViewModel.HandlePageDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, maxScroll, model.logViewModel.logScrollY) // Should stay at maxScroll
	})

	t.Run("HandlePageDown with filtered logs", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Error 1", "Info 1", "Error 2", "Info 2", "Error 3", "Info 3", "Error 4", "Info 4", "Error 5"},
				logScrollY: 0,
				FilterViewModel: FilterViewModel{
					filterMode:   true,
					filterText:   "Error",
					filteredLogs: []string{"Error 1", "Error 2", "Error 3", "Error 4", "Error 5"},
				},
			},
			Height: 8, // pageSize = 8-4 = 4, visibleHeight = 4-2 = 2
		}

		maxScroll := model.logViewModel.calculateMaxScroll(model)

		// Page through until we reach maxScroll
		for model.logViewModel.logScrollY < maxScroll {
			model.logViewModel.HandlePageDown(model)
		}
		assert.Equal(t, maxScroll, model.logViewModel.logScrollY)

		// Should not scroll beyond max
		cmd := model.logViewModel.HandlePageDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, maxScroll, model.logViewModel.logScrollY)
	})

	t.Run("HandlePageUp moves up by page", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Line 2", "Line 3", "Line 4", "Line 5", "Line 6", "Line 7", "Line 8", "Line 9", "Line 10", "Line 11", "Line 12", "Line 13", "Line 14", "Line 15"},
				logScrollY: 12,
			},
			Height: 10, // pageSize = 10-4 = 6, pageJump = 6-2 = 4
		}

		pageJump := model.PageSize() - 2

		// First page up
		cmd := model.logViewModel.HandlePageUp(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 12-pageJump, model.logViewModel.logScrollY) // Should move up by page jump

		// Keep paging up until we reach 0
		for model.logViewModel.logScrollY > 0 {
			model.logViewModel.HandlePageUp(model)
		}
		assert.Equal(t, 0, model.logViewModel.logScrollY) // Should stop at 0

		// Try to scroll above 0
		cmd = model.logViewModel.HandlePageUp(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY) // Should stay at 0
	})

	t.Run("HandlePageUp with small scroll position", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Line 2", "Line 3", "Line 4", "Line 5", "Line 6", "Line 7", "Line 8"},
				logScrollY: 1,
			},
			Height: 8, // pageJump = (8-4)-2 = 2, scroll 1 < 2 → clamp to 0
		}

		cmd := model.logViewModel.HandlePageUp(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY) // Should stop at 0 when page up would go negative
	})

	t.Run("HandlePageDown with empty logs", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{},
				logScrollY: 0,
			},
			Height: 10,
		}

		cmd := model.logViewModel.HandlePageDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY) // Should stay at 0 for empty logs
	})

	t.Run("HandlePageUp with empty logs", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{},
				logScrollY: 0,
			},
			Height: 10,
		}

		cmd := model.logViewModel.HandlePageUp(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY) // Should stay at 0 for empty logs
	})

	t.Run("HandleBack returns to process list", func(t *testing.T) {
		model := &Model{
			currentView: LogView,
			viewHistory: []ViewType{ComposeProcessListView},
			logViewModel: LogViewModel{
				container: docker.NewContainer("container-id", "container-name", "running", "running"),
			},
		}

		cmd := model.logViewModel.HandleBack(model)
		assert.Nil(t, cmd) // Now returns nil as it just switches view
		assert.Equal(t, ComposeProcessListView, model.currentView)
	})

	t.Run("HandleBack returns to dind list for dind logs", func(t *testing.T) {
		model := &Model{
			currentView: LogView,
			viewHistory: []ViewType{DindProcessListView},
			logViewModel: LogViewModel{
				container: docker.NewDindContainer("container-id", "container-name", "dind-container-id", "dind-container-name", "running"),
			},
			dindProcessListViewModel: DindProcessListViewModel{
				hostContainer: docker.NewDindContainer("host-container-id", "host-container-name", "dind-container-id", "dind-container-name", "running"),
			},
		}

		cmd := model.logViewModel.HandleBack(model)
		assert.Nil(t, cmd) // Now returns nil as it just switches view
		assert.Equal(t, DindProcessListView, model.currentView)
	})
}

func TestLogView_Search(t *testing.T) {
	t.Run("search finds matches", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Error on line 1", "Info on line 2", "Error on line 3"},
				logScrollY: 0,
				SearchViewModel: SearchViewModel{
					searchText: "Error",
				},
			},
			width:  100,
			Height: 10,
		}

		// Verify search would highlight Error
		result := stripANSI(model.logViewModel.render(model, 10))
		assert.Contains(t, result, "Error")
	})

	t.Run("HandleNextSearchResult navigates to next result", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{"Line 1", "Error here", "Line 3", "Error there"},
				SearchViewModel: SearchViewModel{
					searchText:       "Error",
					currentSearchIdx: 0,
				},
				logSearchMatches: []logSearchMatch{
					{lineIndex: 1, start: 0, end: 5},
					{lineIndex: 3, start: 0, end: 5},
				},
				logScrollY: 0,
			},
			Height: 9, // 9 - 4 = 5 visible lines
		}

		cmd := model.logViewModel.HandleNextSearchResult(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 1, model.logViewModel.currentSearchIdx)
		// targetLine - Height/2 + 3 = 3 - 4 + 3 = 2, clamped to maxScroll=1.
		assert.Equal(t, 1, model.logViewModel.logScrollY)

		// Wrap around
		cmd = model.logViewModel.HandleNextSearchResult(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.currentSearchIdx)
	})

	t.Run("HandlePrevSearchResult navigates to previous result", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{"Line 1", "Error here", "Line 3", "Error there"},
				SearchViewModel: SearchViewModel{
					searchText:       "Error",
					currentSearchIdx: 1,
				},
				logSearchMatches: []logSearchMatch{
					{lineIndex: 1, start: 0, end: 5},
					{lineIndex: 3, start: 0, end: 5},
				},
				logScrollY: 0,
			},
			Height: 9,
		}

		cmd := model.logViewModel.HandlePrevSearchResult(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.currentSearchIdx)
		assert.Equal(t, 0, model.logViewModel.logScrollY)
	})
}

func TestLogView_AutoScroll(t *testing.T) {
	t.Run("auto-scrolls to bottom when new logs arrive", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Line 2", "Line 3"},
				logScrollY: 0,
			},
			Height:      10,
			currentView: LogView,
		}

		// Simulate receiving new log lines
		msg := logLinesMsg{
			lines: []string{"Line 4", "Line 5", "Line 6", "Line 7", "Line 8", "Line 9", "Line 10"},
		}

		newModel, _ := model.Update(msg)
		m := newModel.(*Model)

		// Should auto-scroll to bottom
		// visibleHeight = PageSize() - 2 = (10 - 4) - 2 = 4
		// maxScroll = 10 - 4 = 6
		assert.Equal(t, 6, m.logViewModel.logScrollY)
	})
}

func TestLogView_Update(t *testing.T) {
	t.Run("handles logLinesMsg success", func(t *testing.T) {
		model := &Model{
			currentView: LogView,
			loading:     true,
			Height:      10,
			logViewModel: LogViewModel{
				logScrollY: 0,
				logs:       []string{},
			},
		}

		lines := []string{"Line 1", "Line 2", "Line 3", "Line 4", "Line 5", "Line 6", "Line 7", "Line 8", "Line 9", "Line 10", "Line 11", "Line 12"}
		msg := logLinesMsg{
			lines: lines,
		}

		newModel, cmd := model.Update(msg)
		m := newModel.(*Model)

		assert.True(t, m.loading) // logLinesMsg doesn't change loading state
		assert.Nil(t, m.err)
		assert.Equal(t, 12, len(m.logViewModel.logs))
		// Should auto-scroll to end
		// visibleHeight = PageSize() - 2 = (10 - 4) - 2 = 4
		// maxScroll = 12 - 4 = 8
		assert.Equal(t, 8, m.logViewModel.logScrollY)
		assert.NotNil(t, cmd) // Should return pollLogsContinue command
	})

	t.Run("handles logLineMsg", func(t *testing.T) {
		model := &Model{
			currentView: LogView,
			Height:      10,
			logViewModel: LogViewModel{
				logScrollY: 0,
				logs:       []string{"Line 1", "Line 2"},
			},
		}

		msg := logLinesMsg{
			lines: []string{"Line 3"},
		}

		newModel, cmd := model.Update(msg)
		m := newModel.(*Model)

		assert.Equal(t, 3, len(m.logViewModel.logs))
		assert.Equal(t, "Line 3", m.logViewModel.logs[2])
		assert.NotNil(t, cmd) // logLinesMsg now always returns a command to continue polling
	})
}

func TestLogView_FilterMode(t *testing.T) {
	t.Run("filters logs based on filterText", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"ERROR: Database connection failed", "INFO: Server started", "ERROR: Invalid request", "DEBUG: Processing"},
				logScrollY: 0,
				FilterViewModel: FilterViewModel{
					filterText:   "ERROR",
					filterMode:   true,
					filteredLogs: []string{"ERROR: Database connection failed", "ERROR: Invalid request"},
				},
			},
			width:  100,
			Height: 10,
		}

		result := stripANSI(model.logViewModel.render(model, 10))

		// Should only show ERROR lines
		assert.Contains(t, result, "ERROR: Database connection failed")
		assert.Contains(t, result, "ERROR: Invalid request")
		assert.NotContains(t, result, "INFO: Server started")
		assert.NotContains(t, result, "DEBUG: Processing")
	})

	t.Run("shows no match message", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Info: something", "Debug: another"},
				logScrollY: 0,
				FilterViewModel: FilterViewModel{
					filterText:   "error",
					filterMode:   true,
					filteredLogs: []string{},
				},
			},
			width:  100,
			Height: 10,
		}

		result := model.logViewModel.render(model, 10)

		assert.Contains(t, result, "No logs match the filter")
	})
}

func TestLogView_EmptyLogs(t *testing.T) {
	t.Run("handles empty logs gracefully", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{},
				logScrollY: 0,
			},
			width:  100,
			Height: 10,
		}

		// Test all navigation operations
		cmd := model.logViewModel.HandleDown(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY)

		cmd = model.logViewModel.HandleUp()
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY)

		cmd = model.logViewModel.HandleGoToEnd(model)
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY)

		cmd = model.logViewModel.HandleGoToBeginning()
		assert.Nil(t, cmd)
		assert.Equal(t, 0, model.logViewModel.logScrollY)

		// Should show empty message
		result := model.logViewModel.render(model, 10)
		assert.Contains(t, result, "No logs available")
	})
}

func TestLogView_ScrollIndicator(t *testing.T) {
	t.Run("shows scroll indicator when logs exceed Height", func(t *testing.T) {
		logs := make([]string, 20)
		for i := 0; i < 20; i++ {
			logs[i] = fmt.Sprintf("Log line %d", i+1)
		}

		model := &Model{
			logViewModel: LogViewModel{
				logs:       logs,
				logScrollY: 5,
			},
			width:  100,
			Height: 10, // 10 - 4 = 6 visible lines
		}

		result := model.logViewModel.render(model, 6)

		// Should show scroll indicator: [6-9/20]
		assert.Contains(t, result, "[6-9/20]")
	})

	t.Run("shows filtered count in scroll indicator", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Error 1", "Info 1", "Error 2", "Info 2"},
				logScrollY: 0,
				FilterViewModel: FilterViewModel{
					filteredLogs: []string{"Error 1", "Error 2"},
					filterMode:   true,
					filterText:   "Error",
				},
			},
			width:  100,
			Height: 5, // 5 - 4 = 1 visible line
		}

		result := model.logViewModel.render(model, 1)

		// Should show filtered indicator
		assert.Contains(t, result, "(filtered from 4)")
	})
}

func TestLogView_SearchHighlighting(t *testing.T) {
	t.Run("highlights search text", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"This contains ERROR in the text"},
				logScrollY: 0,
				SearchViewModel: SearchViewModel{
					searchText: "ERROR",
					searchMode: false,
				},
				FilterViewModel: FilterViewModel{
					filterMode: false,
				},
			},
			width:  100,
			Height: 10,
		}

		result := model.logViewModel.render(model, 10)

		// Should contain the line with ERROR
		assert.Contains(t, result, "ERROR")
	})

	t.Run("uses different colors for current vs other search matches", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{
					"first ERROR line",
					"second ERROR line",
				},
				logScrollY: 0,
				SearchViewModel: SearchViewModel{
					searchText:       "ERROR",
					currentSearchIdx: 1,
					searchMode:       false,
				},
				logSearchMatches: []logSearchMatch{
					{lineIndex: 0, start: 6, end: 11},
					{lineIndex: 1, start: 7, end: 12},
				},
				FilterViewModel: FilterViewModel{
					filterMode: false,
				},
			},
			width:  100,
			Height: 10,
		}

		result := model.logViewModel.render(model, 10)

		currentStyle := searchCurrentMatchStyle.Render("ERROR")
		otherStyle := searchMatchStyle.Render("ERROR")
		assert.Contains(t, result, currentStyle)
		assert.Contains(t, result, otherStyle)
		assert.NotEqual(t, currentStyle, otherStyle)
	})

	t.Run("marks current search result", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{"Line 1", "Error here", "Line 3"},
				logScrollY: 0,
				SearchViewModel: SearchViewModel{
					searchText:       "Error",
					currentSearchIdx: 0,
					searchMode:       false,
				},
				logSearchMatches: []logSearchMatch{
					{lineIndex: 1, start: 0, end: 5},
				},
				FilterViewModel: FilterViewModel{
					filterMode: false,
				},
			},
			width:  100,
			Height: 10,
		}

		result := model.logViewModel.render(model, 10)

		// Should mark the current search result with >
		lines := strings.Split(stripANSI(result), "\n")
		foundMarker := false
		for _, line := range lines {
			if strings.HasPrefix(line, "> ") && strings.Contains(line, "Error here") {
				foundMarker = true
				break
			}
		}
		assert.True(t, foundMarker, "Should mark current search result with >")
	})
}

func TestLogView_PerformLogSearch(t *testing.T) {
	model := &Model{
		logViewModel: LogViewModel{
			logs: []string{
				"no match",
				"ERROR once",
				strings.Repeat("x", 70) + " ERROR twice ERROR thrice",
			},
			LogReaderManager: LogReaderManager{wrapText: true},
			SearchViewModel: SearchViewModel{
				searchText: "ERROR",
			},
		},
		width:  80,
		Height: 20,
	}

	model.logViewModel.PerformLogSearch(model)
	assert.Len(t, model.logViewModel.logSearchMatches, 3)
	assert.Equal(t, 1, model.logViewModel.logSearchMatches[0].lineIndex)
	assert.Equal(t, 2, model.logViewModel.logSearchMatches[1].lineIndex)
	assert.Equal(t, 2, model.logViewModel.logSearchMatches[2].lineIndex)
}

func TestLogView_WrappedSearchMarker(t *testing.T) {
	longLine := strings.Repeat("x", 70) + " ERROR first and ERROR second"
	secondStart := strings.Index(longLine, "ERROR second")

	model := &Model{
		logViewModel: LogViewModel{
			logs: []string{longLine},
			LogReaderManager: LogReaderManager{
				wrapText: true,
			},
			SearchViewModel: SearchViewModel{
				searchText:       "ERROR",
				currentSearchIdx: 1,
				searchMode:       false,
			},
			logSearchMatches: []logSearchMatch{
				{lineIndex: 0, start: 71, end: 76},
				{lineIndex: 0, start: secondStart, end: secondStart + 5},
			},
		},
		width:  80,
		Height: 10,
	}

	result := stripANSI(model.logViewModel.render(model, 10))
	lines := strings.Split(strings.TrimRight(result, "\n"), "\n")

	foundSecondMatchMarker := false
	for _, line := range lines {
		if strings.HasPrefix(line, "> ") && strings.Contains(line, "ERROR second") {
			foundSecondMatchMarker = true
			break
		}
	}
	assert.True(t, foundSecondMatchMarker, "current match on wrapped row should use > marker")
	assert.NotContains(t, lines[0], "> ERROR first", "first wrapped row should not be marked when second match is current")
}

func TestLogView_WrapAndHorizontalScroll(t *testing.T) {
	longLine := strings.Repeat("a", 10) + strings.Repeat("b", 100)
	wrapLine := strings.Repeat("A", 120)

	t.Run("nowrap shows a horizontal slice of long lines", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs:       []string{longLine},
				logScrollY: 0,
				LogReaderManager: LogReaderManager{
					wrapText: false,
				},
			},
			width:  80,
			Height: 10,
		}

		result := stripANSI(model.logViewModel.render(model, 10))
		contentLine := strings.Split(result, "\n")[0]
		assert.True(t, strings.HasPrefix(contentLine, "  "+strings.Repeat("a", 10)))
	})

	t.Run("horizontal scroll reveals later columns", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{longLine},
				LogReaderManager: LogReaderManager{
					wrapText: false,
				},
				logScrollX: 10,
			},
			width:  80,
			Height: 10,
		}

		result := stripANSI(model.logViewModel.render(model, 10))
		contentLine := strings.Split(result, "\n")[0]
		assert.True(t, strings.HasPrefix(contentLine, "  "+strings.Repeat("b", 10)))
		assert.NotContains(t, contentLine, "a")
	})

	t.Run("toggle wrap resets horizontal scroll", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{longLine},
				LogReaderManager: LogReaderManager{
					wrapText: false,
				},
				logScrollX: 10,
			},
			width:  80,
			Height: 10,
		}

		model.logViewModel.HandleToggleWrap()
		assert.True(t, model.logViewModel.WrapText())
		assert.Equal(t, 0, model.logViewModel.logScrollX)
	})

	t.Run("wrap mode uses lipgloss wrapping", func(t *testing.T) {
		model := &Model{
			logViewModel: LogViewModel{
				logs: []string{wrapLine},
				LogReaderManager: LogReaderManager{
					wrapText: true,
				},
			},
			width:  80,
			Height: 10,
		}

		result := stripANSI(model.logViewModel.render(model, 10))
		lines := strings.Split(strings.TrimRight(result, "\n"), "\n")
		assert.Greater(t, len(lines), 1, "wrapped long line should span multiple rows")
	})
}

// TestLogView_FilterHorizontalScroll guards against the previous bug where the
// nowrap path would highlight first and then slice — the slice would cut
// through ANSI escape sequences, leaving stray characters in the output.
func TestLogView_FilterHorizontalScroll(t *testing.T) {
	// "MATCH" starts at byte offset 50; with scrollX=40 and width=82
	// (effectiveWidth=80) the visible slice spans bytes 40..120 — both the
	// pre-match and the match itself land inside the window.
	line := strings.Repeat("a", 50) + "MATCH" + strings.Repeat("b", 100)

	model := &Model{
		logViewModel: LogViewModel{
			logs:       []string{line},
			logScrollX: 40,
			LogReaderManager: LogReaderManager{
				wrapText: false,
			},
			FilterViewModel: FilterViewModel{
				filterMode:   true,
				filterText:   "MATCH",
				filteredLogs: []string{line},
			},
		},
		width:  82,
		Height: 10,
	}

	rendered := model.logViewModel.render(model, 10)
	plain := stripANSI(rendered)
	content := strings.Split(plain, "\n")[0]

	// Sanity: the slice begins at column 40 (still in the leading 'a' block)
	// and includes "MATCH" followed by the trailing 'b' block.
	assert.True(t, strings.HasPrefix(content, "  "+strings.Repeat("a", 10)+"MATCH"),
		"visible slice should start at scrollX and include the match, got %q", content)
	assert.Contains(t, content, "MATCH")

	// The filter highlight wraps "MATCH" with ANSI escapes. With the fix,
	// those escapes appear intact around the match within the slice.
	highlighted := searchMatchStyle.Render("MATCH")
	assert.Contains(t, rendered, highlighted,
		"filter highlight must survive horizontal slicing")
}

func TestLogView_Integration(t *testing.T) {
	t.Run("complete log view workflow", func(t *testing.T) {
		// Start with process list view
		model := &Model{
			currentView: ComposeProcessListView,
			width:       100,
			Height:      20,
		}

		// Show logs for a container
		container := docker.NewContainer("container-id", "my-app", "running", "running")
		cmd := model.logViewModel.StreamContainerLogs(model, container)
		assert.NotNil(t, cmd)
		assert.Equal(t, LogView, model.currentView)
		assert.Equal(t, "my-app", model.logViewModel.container.GetName())

		// Simulate receiving logs
		msg := logLinesMsg{
			lines: []string{"Log 1", "Log 2", "Log 3"},
		}
		_, _ = model.Update(msg)
		assert.Equal(t, 3, len(model.logViewModel.logs))

		// Go back to process list
		_ = model.logViewModel.HandleBack(model)
		assert.Equal(t, ComposeProcessListView, model.currentView)
	})
}

func TestDisplayLogsCachesPrettyJSON(t *testing.T) {
	vm := &LogViewModel{
		logs:       []string{`{"a":1}`, "plain text"},
		prettyJSON: true,
	}

	first := vm.displayLogs()
	assert.Equal(t, "{\n  \"a\": 1\n}", first[0])
	assert.Equal(t, "plain text", first[1])
	assert.Len(t, vm.prettyJSONCache, 2)

	second := vm.displayLogs()
	assert.Equal(t, first, second)

	model := &Model{}
	vm.ToggleJSONFormatting(model)
	assert.Nil(t, vm.prettyJSONCache)
	assert.Equal(t, vm.logs, vm.displayLogs())
}
