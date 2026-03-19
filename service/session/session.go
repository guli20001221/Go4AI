package session

import (
	"GopherAI/common/aihelper"
	"GopherAI/common/code"
	messagedao "GopherAI/dao/message"
	sessiondao "GopherAI/dao/session"
	"GopherAI/model"
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

var ctx = context.Background()

func GetUserSessionsByUserName(userName string) ([]model.SessionInfo, error) {
	dbSessions, err := sessiondao.GetSessionsByUserName(userName)
	if err != nil {
		return nil, err
	}

	sessionIDs := make([]string, 0, len(dbSessions))
	for _, item := range dbSessions {
		if shouldBackfillSessionTitle(item.Title, item.ID) {
			sessionIDs = append(sessionIDs, item.ID)
		}
	}

	firstQuestionsBySession := map[string]string{}
	if len(sessionIDs) > 0 {
		messages, err := messagedao.GetMessagesBySessionIDs(sessionIDs)
		if err != nil {
			return nil, err
		}
		for _, msg := range messages {
			if !msg.IsUser {
				continue
			}
			if _, exists := firstQuestionsBySession[msg.SessionID]; exists {
				continue
			}
			firstQuestionsBySession[msg.SessionID] = msg.Content
		}
	}

	sessionInfos := make([]model.SessionInfo, 0, len(dbSessions))
	for _, item := range dbSessions {
		title := item.Title
		if shouldBackfillSessionTitle(title, item.ID) {
			if question := firstQuestionsBySession[item.ID]; question != "" {
				title = buildSessionTitle(question)
				if err := sessiondao.UpdateSessionTitle(item.ID, title); err != nil {
					log.Printf("update session title failed for %s: %v", item.ID, err)
				}
			}
		}
		if title == "" {
			title = "New Session"
		}
		sessionInfos = append(sessionInfos, model.SessionInfo{
			SessionID: item.ID,
			Title:     title,
		})
	}

	return sessionInfos, nil
}

func CreateSessionAndSendMessage(userName string, userQuestion string, modelType string) (string, string, code.Code) {
	newSession := &model.Session{
		ID:       uuid.New().String(),
		UserName: userName,
		Title:    buildSessionTitle(userQuestion),
	}
	createdSession, err := sessiondao.CreateSession(newSession)
	if err != nil {
		log.Println("CreateSessionAndSendMessage CreateSession error:", err)
		return "", "", code.CodeServerBusy
	}

	manager := aihelper.GetGlobalManager()
	config := map[string]interface{}{
		"apiKey":   "your-api-key",
		"username": userName,
	}
	helper, err := manager.GetOrCreateAIHelper(userName, createdSession.ID, modelType, config)
	if err != nil {
		log.Println("CreateSessionAndSendMessage GetOrCreateAIHelper error:", err)
		return "", "", code.AIModelFail
	}

	aiResponse, err := helper.GenerateResponse(userName, ctx, userQuestion)
	if err != nil {
		log.Println("CreateSessionAndSendMessage GenerateResponse error:", err)
		return "", "", code.AIModelFail
	}

	return createdSession.ID, aiResponse.Content, code.CodeSuccess
}

func CreateStreamSessionOnly(userName string, userQuestion string) (string, code.Code) {
	newSession := &model.Session{
		ID:       uuid.New().String(),
		UserName: userName,
		Title:    buildSessionTitle(userQuestion),
	}
	createdSession, err := sessiondao.CreateSession(newSession)
	if err != nil {
		log.Println("CreateStreamSessionOnly CreateSession error:", err)
		return "", code.CodeServerBusy
	}
	return createdSession.ID, code.CodeSuccess
}

func StreamMessageToExistingSession(userName string, sessionID string, userQuestion string, modelType string, writer http.ResponseWriter) code.Code {
	flusher, ok := writer.(http.Flusher)
	if !ok {
		log.Println("StreamMessageToExistingSession: streaming unsupported")
		return code.CodeServerBusy
	}

	manager := aihelper.GetGlobalManager()
	config := map[string]interface{}{
		"apiKey":   "your-api-key",
		"username": userName,
	}
	helper, err := manager.GetOrCreateAIHelper(userName, sessionID, modelType, config)
	if err != nil {
		log.Println("StreamMessageToExistingSession GetOrCreateAIHelper error:", err)
		return code.AIModelFail
	}

	cb := func(msg string) {
		log.Printf("[SSE] Sending chunk: %s (len=%d)\n", msg, len(msg))
		if _, err := writer.Write([]byte("data: " + msg + "\n\n")); err != nil {
			log.Println("[SSE] Write error:", err)
			return
		}
		flusher.Flush()
	}

	if _, err := helper.StreamResponse(userName, ctx, cb, userQuestion); err != nil {
		log.Println("StreamMessageToExistingSession StreamResponse error:", err)
		return code.AIModelFail
	}

	if _, err := writer.Write([]byte("data: [DONE]\n\n")); err != nil {
		log.Println("StreamMessageToExistingSession write DONE error:", err)
		return code.AIModelFail
	}
	flusher.Flush()

	return code.CodeSuccess
}

func CreateStreamSessionAndSendMessage(userName string, userQuestion string, modelType string, writer http.ResponseWriter) (string, code.Code) {
	sessionID, codeValue := CreateStreamSessionOnly(userName, userQuestion)
	if codeValue != code.CodeSuccess {
		return "", codeValue
	}

	codeValue = StreamMessageToExistingSession(userName, sessionID, userQuestion, modelType, writer)
	if codeValue != code.CodeSuccess {
		return sessionID, codeValue
	}

	return sessionID, code.CodeSuccess
}

func ChatSend(userName string, sessionID string, userQuestion string, modelType string) (string, code.Code) {
	manager := aihelper.GetGlobalManager()
	config := map[string]interface{}{
		"apiKey":   "your-api-key",
		"username": userName,
	}
	helper, err := manager.GetOrCreateAIHelper(userName, sessionID, modelType, config)
	if err != nil {
		log.Println("ChatSend GetOrCreateAIHelper error:", err)
		return "", code.AIModelFail
	}

	aiResponse, err := helper.GenerateResponse(userName, ctx, userQuestion)
	if err != nil {
		log.Println("ChatSend GenerateResponse error:", err)
		return "", code.AIModelFail
	}

	return aiResponse.Content, code.CodeSuccess
}

func GetChatHistory(userName string, sessionID string) ([]model.History, code.Code) {
	manager := aihelper.GetGlobalManager()
	helper, exists := manager.GetAIHelper(userName, sessionID)
	if !exists {
		return nil, code.CodeServerBusy
	}

	messages := helper.GetMessages()
	history := make([]model.History, 0, len(messages))
	for i, msg := range messages {
		history = append(history, model.History{
			IsUser:  i%2 == 0,
			Content: msg.Content,
		})
	}

	return history, code.CodeSuccess
}

func ChatStreamSend(userName string, sessionID string, userQuestion string, modelType string, writer http.ResponseWriter) code.Code {
	return StreamMessageToExistingSession(userName, sessionID, userQuestion, modelType, writer)
}

func DeleteSession(userName string, sessionID string) code.Code {
	currentSession, err := sessiondao.GetSessionByID(sessionID)
	if err != nil {
		return code.CodeServerBusy
	}
	if currentSession.UserName != userName {
		return code.CodeInvalidParams
	}

	if err := messagedao.DeleteMessagesBySessionID(sessionID); err != nil {
		log.Println("DeleteSession delete messages error:", err)
		return code.CodeServerBusy
	}
	if err := sessiondao.DeleteSessionByIDAndUserName(sessionID, userName); err != nil {
		log.Println("DeleteSession delete session error:", err)
		return code.CodeServerBusy
	}

	aihelper.GetGlobalManager().RemoveAIHelper(userName, sessionID)
	return code.CodeSuccess
}

func buildSessionTitle(question string) string {
	const maxRunes = 20

	normalized := strings.Join(strings.Fields(strings.TrimSpace(question)), " ")
	if normalized == "" {
		return "New Session"
	}

	runes := []rune(normalized)
	if len(runes) <= maxRunes {
		return normalized
	}

	return string(runes[:maxRunes]) + "..."
}

func shouldBackfillSessionTitle(title string, sessionID string) bool {
	trimmedTitle := strings.TrimSpace(title)
	trimmedSessionID := strings.TrimSpace(sessionID)
	return trimmedTitle == "" || trimmedTitle == trimmedSessionID
}

func selectNextSessionIDAfterDeletion(sessionIDs []string, deletedSessionID string) string {
	if len(sessionIDs) <= 1 {
		return ""
	}
	for index, sessionID := range sessionIDs {
		if sessionID != deletedSessionID {
			continue
		}
		if index > 0 {
			return sessionIDs[index-1]
		}
		if index+1 < len(sessionIDs) {
			return sessionIDs[index+1]
		}
	}
	return ""
}
