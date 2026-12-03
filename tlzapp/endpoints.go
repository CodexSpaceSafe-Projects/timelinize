/*
	Timelinize
	Copyright (c) 2013 Matthew Holt

	This program is free software: you can redistribute it and/or modify
	it under the terms of the GNU Affero General Public License as published
	by the Free Software Foundation, either version 3 of the License, or
	(at your option) any later version.

	This program is distributed in the hope that it will be useful,
	but WITHOUT ANY WARRANTY; without even the implied warranty of
	MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
	GNU Affero General Public License for more details.

	You should have received a copy of the GNU Affero General Public License
	along with this program.  If not, see <https://www.gnu.org/licenses/>.
*/

package tlzapp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"

	"github.com/timelinize/timelinize/timeline"
)

func (app *App) registerCommands() {
	// TODO: register flags with flag package... and command help... these will probably need to know the payload structure...
	// TODO: make endpoint URIs consistent with App methods and frontend function names
	app.commands = map[string]Endpoint{
		"add-entity": {
			Handler: app.server.handleAddEntity,
			Method:  http.MethodPost,
			Payload: addEntityPayload{},
			Help:    "创建实体。",
		},
		"build-info": {
			Handler: app.server.handleBuildInfo,
			Method:  http.MethodGet,
			Help:    "显示此构建版本的信息。",
		},
		"cancel-jobs": {
			Handler: app.server.handleCancelJobs,
			Method:  http.MethodPost,
			Payload: jobsPayload{},
			Help:    "取消正在运行的任务。",
		},
		"change-settings": {
			Handler: app.server.handleChangeSettings,
			Method:  http.MethodPost,
			Payload: changeSettingsPayload{},
			Help:    "更改设置。",
		},
		"close-repository": {
			Handler: app.server.handleCloseRepo,
			Method:  http.MethodPost,
			Payload: "",
			Help:    "关闭时间线。",
		},
		"conversation": {
			Handler: app.server.handleConversation,
			Method:  http.MethodPost,
			Payload: timeline.ItemSearchParams{},
			Help:    "加载一个对话。",
		},
		"data-sources": {
			Handler: app.server.handleGetDataSources,
			Method:  http.MethodGet,
			Help:    "返回支持的数据来源。",
		},
		"delete-items": {
			Handler: app.server.handleDeleteItems,
			Method:  http.MethodDelete,
			Payload: deleteItemsPayload{},
			Help:    "从时间线删除条目。",
		},
		"file-stat": {
			Handler: app.server.handleFileStat,
			Method:  http.MethodPost,
			Payload: "",
			Help:    "返回文件或文件夹的基本信息。",
		},
		"file-listing": {
			Handler: app.server.handleFileListing,
			Method:  http.MethodPost,
			Payload: payloadFileListing{},
			Help:    "列出指定路径中的文件。",
		},
		"file-selector-roots": {
			Handler: app.server.handleFileSelectorRoots,
			Method:  http.MethodGet,
			Help:    "返回文件选择器的根路径列表。",
		},
		"get-entity": {
			Handler: app.server.handleGetEntity,
			Method:  http.MethodPost,
			Payload: getEntityPayload{},
			Help:    "返回指定实体的信息。",
		},
		"import": {
			Handler: app.server.handleImport,
			Method:  http.MethodPost,
			Payload: ImportParameters{},
			Help:    "启动导入任务。",
		},
		"item-classifications": {
			Handler: app.server.handleItemClassifications,
			Method:  http.MethodPost,
			Payload: "",
			Help:    "返回指定时间线的条目分类。",
		},
		"jobs": {
			Handler:     app.server.handleJobs,
			Method:      methodQuery,
			Payload:     jobsPayload{},
			ContentType: JSON,
			Help:        "获取任务的当前状态。",
		},
		"logs": {
			Handler: app.server.handleLogs,
			Method:  http.MethodGet,
			Help:    "建立 WebSocket 连接以发送日志。",
		},
		"merge-entities": {
			Handler: app.server.handleMergeEntities,
			Method:  http.MethodPost,
			Payload: mergeEntitiesPayload{},
			Help:    "合并两个实体。",
		},
		"next-graph": {
			Handler: app.server.handleNextGraph,
			Method:  http.MethodGet,
			Help:    "获取交互式导入中的下一组关联数据。",
		},
		"open-repositories": {
			Handler: app.server.handleRepos,
			Method:  http.MethodGet,
			Help:    "返回已打开的时间线。",
		},
		"open-repository": {
			Handler: app.server.handleOpenRepo,
			Method:  http.MethodPost,
			Payload: openRepoPayload{},
			Help:    "打开时间线。",
		},
		"pause-job": {
			Handler: app.server.handlePauseJob,
			Method:  http.MethodPost,
			Payload: jobPayload{},
			Help:    "暂停正在运行的任务。",
		},
		"plan-import": {
			Handler: app.server.handlePlanImport,
			Method:  http.MethodPost,
			Payload: PlannerOptions{},
			Help:    "生成导入计划。",
		},
		"recent-conversations": {
			Handler: app.server.handleRecentConversations,
			Method:  http.MethodPost,
			Payload: timeline.ItemSearchParams{},
			Help:    "加载最近的对话。",
		},
		"repository-empty": {
			Handler: app.server.handleRepositoryEmpty,
			Method:  http.MethodPost,
			Payload: "",
			Help:    "检查时间线是否为空。",
		},
		"settings": {
			Handler: app.server.handleSettings,
			Method:  http.MethodGet,
			Help:    "返回应用及已打开时间线的设置。",
		},
		"submit-graph": {
			Handler: app.server.handleSubmitGraph,
			Method:  http.MethodPost,
			Payload: submitGraphPayload{},
			Help:    "提交一组关联数据以供交互式导入处理。",
		},
		"search-entities": {
			Handler: app.server.handleSearchEntities,
			Method:  http.MethodPost,
			Payload: timeline.EntitySearchParams{},
			Help:    "在时间线中查找和筛选实体。",
		},
		"search-items": {
			Handler: app.server.handleSearchItems,
			Method:  http.MethodPost,
			Payload: timeline.ItemSearchParams{},
			Help:    "在时间线中查找和筛选条目。",
		},
		"start-job": {
			Handler: app.server.handleStartJob,
			Method:  http.MethodPost,
			Payload: jobPayload{},
			Help:    "启动任务。",
		},
		"charts": {
			Handler: app.server.handleCharts,
			Method:  http.MethodGet,
			Help:    "返回图表所需的时间线统计数据。",
		},
		"unpause-job": {
			Handler: app.server.handleUnpauseJob,
			Method:  http.MethodPost,
			Payload: jobPayload{},
			Help:    "继续已暂停的任务。",
		},
	}
}

type Endpoint struct {
	Method      string
	ContentType ContentType
	Payload     any
	Handler     handlerFunc
	Help        string
}

// GetContentType returns the Content-Type of the endpoint
// considering its default of JSON if method is POST, PUT, PATCH, or DELETE.
func (e Endpoint) GetContentType() ContentType {
	if e.ContentType == None && e.Payload != nil &&
		(e.Method == http.MethodPost || e.Method == http.MethodPut ||
			e.Method == http.MethodPatch || e.Method == http.MethodDelete ||
			e.Method == methodQuery) {
		return JSON
	}
	return e.ContentType
}

// GET but officially supports a request body.
const methodQuery = "QUERY"

type ctxKey string

var ctxKeyPayload ctxKey = "payload"

func (e Endpoint) ServeHTTP(w http.ResponseWriter, r *http.Request) error {
	switch e.GetContentType() {
	case JSON:
		payload := reflect.New(reflect.TypeOf(e.Payload)).Interface()
		if r.ContentLength > 0 {
			err := json.NewDecoder(r.Body).Decode(&payload)
			if err != nil {
				return Error{
					Err:        err,
					HTTPStatus: http.StatusBadRequest,
					Log:        "decoding request body as JSON",
					Message:    "请求正文中的 JSON 无效。",
				}
			}
		}
		r = r.WithContext(context.WithValue(r.Context(), ctxKeyPayload, payload))
	case Form, None:
	}

	return e.Handler(w, r)
}

func (app *App) CommandLineHelp() string {
	// alphabetize the commands list
	type commandEndpoint struct {
		command  string
		endpoint Endpoint
	}
	commands := make([]commandEndpoint, 0, len(app.commands))
	for command, endpoint := range app.commands {
		commands = append(commands, commandEndpoint{command, endpoint})
	}
	sort.Slice(commands, func(i, j int) bool {
		return commands[i].command < commands[j].command
	})

	sb := new(strings.Builder)

	sb.WriteString(`Timelinize 帮助你在自己的电脑上整理个人数据，保存属于自己的数字记录。

Timelinize 由服务器、命令行客户端和网页客户端组成。你可以通过网页界面、命令行（CLI）
或 HTTP JSON API 使用。命令行和 API 支持相同的命令、输入和输出。

用法
  timelinize [command] [args...]

示例
  $ timelinize
  $ timelinize serve
  $ timelinize search-items --repo ... --data-text ...

可用命令`)

	for _, pair := range commands {
		sb.WriteString("\n  ")
		sb.WriteString(pair.command)

		if pair.endpoint.Payload != nil {
			val := reflect.ValueOf(pair.endpoint.Payload)
			kind := val.Kind()

			switch kind { //nolint:exhaustive
			case reflect.Slice:
				sb.WriteString(" <")
				sb.WriteString(val.Type().Elem().String())
				sb.WriteString("...>")
			case reflect.Struct:
				fields := nestedFields(pair.endpoint.Payload)

				for i, field := range fields {
					jsonStructTag := field.Tag.Get("json")
					if jsonStructTag == "" {
						continue
					}
					dataType := field.Type
					argName, omitEmpty, cut := strings.Cut(jsonStructTag, ",")
					if argName == "-" {
						continue
					}
					if argName != "" {
						argName = strings.ReplaceAll(argName, "_", "-")
					}
					if i > 0 && i%3 == 0 {
						sb.WriteString("\n\t\t")
					}
					optional := cut && omitEmpty == "omitempty"
					if optional {
						fmt.Fprintf(sb, " [--%s <%s>]", argName, dataType)
					} else {
						fmt.Fprintf(sb, " --%s <%s>", argName, dataType)
					}
				}
			default:
				sb.WriteString(" <")
				sb.WriteString(kind.String())
				sb.WriteRune('>')
			}
		}

		sb.WriteString("\n      ")
		sb.WriteString(pair.endpoint.Help)
		sb.WriteRune('\n')
	}

	return sb.String()
}

// nestedFields flattens the struct fields from embedded structs of thing,
// which must be a struct.
func nestedFields(thing any) []reflect.StructField {
	val := reflect.ValueOf(thing)
	typ := reflect.TypeOf(thing)

	var fields []reflect.StructField

	for i := range typ.NumField() {
		typf := typ.Field(i)
		valf := val.Field(i)

		if valf.Kind() == reflect.Struct && typf.Anonymous {
			fields = append(fields, nestedFields(valf.Interface())...)
		} else {
			fields = append(fields, typf)
		}
	}

	return fields
}

// ContentType is an HTTP Content-Type value.
type ContentType string

// Content types that are supported.
const (
	JSON ContentType = "application/json"
	Form ContentType = "application/x-www-form-urlencoded"
	None ContentType = ""
)

const apiBasePath = "/api/"
