package migrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"controle-facil/backend-go/internal/model"
	"controle-facil/backend-go/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func verifyPhaseEightPersistence(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	users := repository.NewUserRepository(pool)
	user, err := users.Create(ctx, repository.CreateUserParams{
		Name:         "Phase Eight Integration",
		Email:        fmt.Sprintf("phase8-%s@example.test", uuid.NewString()),
		PasswordHash: "integration-only-hash",
	})
	if err != nil {
		t.Fatalf("create phase eight actor: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM users WHERE id = $1", user.ID); err != nil {
			t.Errorf("remove phase eight actor: %v", err)
		}
	})

	properties := repository.NewPropertyRepository(pool)
	propertyJSON, err := properties.Create(ctx, model.PropertyInput{
		Title:        model.Optional[string]{Set: true, Value: "Phase Eight Integration Property"},
		Type:         model.Optional[string]{Set: true, Value: "CASA"},
		Address:      model.Optional[string]{Set: true, Value: "Rua de Teste"},
		Neighborhood: model.Optional[string]{Set: true, Value: "Centro"},
		City:         model.Optional[string]{Set: true, Value: "Cidade de Teste"},
		State:        model.Optional[string]{Set: true, Value: "SP"},
	})
	if err != nil {
		t.Fatalf("create phase eight property: %v", err)
	}
	var property struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(propertyJSON, &property); err != nil || property.ID == "" {
		t.Fatalf("decode phase eight property id: property=%s err=%v", propertyJSON, err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM properties WHERE id = $1", property.ID); err != nil {
			t.Errorf("remove phase eight property: %v", err)
		}
	})

	verifyPhaseEightEvents(t, ctx, pool, properties, property.ID, user.ID, user.Name)
	verifyPhaseEightChecklist(t, ctx, pool, property.ID, user.ID, user.Name)
	verifyPhaseEightRegularization(t, ctx, pool, property.ID, user.ID, user.Name)
	verifyPhaseEightPossession(t, ctx, pool, property.ID)
	verifyPhaseEightActiveAssignees(t, ctx, pool, property.ID)
	verifyPhaseEightUserRelationDeletion(t, ctx, pool, property.ID, user.ID)
}

func verifyPhaseEightEvents(t *testing.T, ctx context.Context, pool *pgxpool.Pool, properties *repository.PropertyRepository, propertyID, userID, userName string) {
	t.Helper()
	events := repository.NewEventRepository(pool)
	before, err := events.ListForProperty(ctx, propertyID)
	if err != nil {
		t.Fatalf("list empty property events: %v", err)
	}
	var empty []json.RawMessage
	if err := json.Unmarshal(before, &empty); err != nil || len(empty) != 0 {
		t.Fatalf("expected no initial events, got %s err=%v", before, err)
	}

	occurredAt := time.Date(2026, 11, 12, 14, 30, 0, 0, time.UTC)
	event, err := events.Create(ctx, propertyID, userID, model.EventInput{
		Type:        model.Optional[string]{Set: true, Value: "NOTE"},
		Title:       model.Optional[string]{Set: true, Value: "Verificação documental"},
		Description: model.Optional[string]{Set: true, Value: "Evento de integração"},
		EventDate:   model.Optional[time.Time]{Set: true, Value: occurredAt},
	})
	if err != nil {
		t.Fatalf("create property event: %v", err)
	}
	var created struct {
		Type       string    `json:"type"`
		OccurredAt time.Time `json:"occurredAt"`
		User       *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"user"`
	}
	if err := json.Unmarshal(event, &created); err != nil {
		t.Fatalf("decode created property event: %v", err)
	}
	if created.Type != "NOTE" || !created.OccurredAt.Equal(occurredAt) ||
		created.User == nil || created.User.ID != userID || created.User.Name != userName {
		t.Fatalf("created event did not preserve date/author relation: %+v", created)
	}

	_, err = properties.Update(ctx, propertyID, model.PropertyInput{
		Status: model.Optional[string]{Set: true, Value: "REGULARIZACAO"},
	}, userID)
	if err != nil {
		t.Fatalf("change property status: %v", err)
	}
	listed, err := events.ListForProperty(ctx, propertyID)
	if err != nil {
		t.Fatalf("list property events after transition: %v", err)
	}
	var rows []struct {
		Type  string `json:"type"`
		Title string `json:"title"`
		User  *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"user"`
	}
	if err := json.Unmarshal(listed, &rows); err != nil {
		t.Fatalf("decode property event timeline: %v", err)
	}
	if len(rows) != 2 || rows[0].Type != "STATUS_CHANGE" || rows[0].User == nil ||
		rows[0].User.ID != userID || rows[1].Type != "NOTE" {
		t.Fatalf("status transition/event history relation mismatch: %+v", rows)
	}
	var historyCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM property_status_history
		WHERE property_id = $1 AND to_status = 'REGULARIZACAO'
	`, propertyID).Scan(&historyCount); err != nil {
		t.Fatalf("query property status history: %v", err)
	}
	if historyCount != 1 {
		t.Fatalf("expected one status history row, got %d", historyCount)
	}
}

func verifyPhaseEightChecklist(t *testing.T, ctx context.Context, pool *pgxpool.Pool, propertyID, userID, userName string) {
	t.Helper()
	checklists := repository.NewChecklistRepository(pool)
	initial, err := checklists.Ensure(ctx, propertyID)
	if err != nil {
		t.Fatalf("ensure complete checklist: %v", err)
	}
	var checklist struct {
		ID    string `json:"id"`
		Items []struct {
			ID     string `json:"id"`
			Phase  string `json:"phase"`
			Stage  string `json:"stage"`
			Task   string `json:"task"`
			Status string `json:"status"`
		} `json:"items"`
		Progress struct {
			Total      int `json:"total"`
			Completed  int `json:"completed"`
			Percentage int `json:"percentage"`
		} `json:"progress"`
	}
	if err := json.Unmarshal(initial, &checklist); err != nil {
		t.Fatalf("decode complete checklist: %v", err)
	}
	if len(checklist.Items) != 56 || checklist.Progress.Total != 56 ||
		checklist.Progress.Completed != 0 || checklist.Progress.Percentage != 0 {
		t.Fatalf("checklist defaults/progress mismatch: items=%d progress=%+v", len(checklist.Items), checklist.Progress)
	}
	repeated, err := checklists.Ensure(ctx, propertyID)
	if err != nil {
		t.Fatalf("reconcile checklist defaults: %v", err)
	}
	if err := json.Unmarshal(repeated, &checklist); err != nil || len(checklist.Items) != 56 {
		t.Fatalf("checklist reconciliation duplicated defaults: items=%d err=%v", len(checklist.Items), err)
	}

	dueDate := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	customItem, err := checklists.AddItem(ctx, propertyID, model.ChecklistItemCreateInput{
		Phase:             model.Optional[string]{Set: true, Value: "PERSONALIZADO"},
		Stage:             model.Optional[string]{Set: true, Value: "Documentação"},
		Task:              model.Optional[string]{Set: true, Value: "Validar matrícula"},
		Responsible:       model.Optional[string]{Set: true, Value: "Comprador"},
		ResponsibleUserID: model.Optional[string]{Set: true, Value: userID},
		DueDate:           model.Optional[time.Time]{Set: true, Value: dueDate},
		Notes:             model.Optional[string]{Set: true, Value: "Conferir registro"},
	})
	if err != nil {
		t.Fatalf("create custom checklist item: %v", err)
	}
	var custom struct {
		ID       string `json:"id"`
		Category string `json:"category"`
		Title    string `json:"title"`
	}
	if err := json.Unmarshal(customItem, &custom); err != nil ||
		custom.Category != "Documentação" || custom.Title != "Validar matrícula" {
		t.Fatalf("custom checklist aliases mismatch: item=%s err=%v", customItem, err)
	}

	if _, err := checklists.UpdateItem(ctx, checklist.Items[0].ID, model.ChecklistItemUpdateInput{
		Status: model.Optional[string]{Set: true, Value: "NAO_APLICAVEL"},
	}); err != nil {
		t.Fatalf("mark checklist item not applicable: %v", err)
	}
	if _, err := checklists.UpdateItem(ctx, custom.ID, model.ChecklistItemUpdateInput{
		Status: model.Optional[string]{Set: true, Value: "CONCLUIDO"},
	}); err != nil {
		t.Fatalf("complete custom checklist item: %v", err)
	}

	updated, err := checklists.Ensure(ctx, propertyID)
	if err != nil {
		t.Fatalf("load checklist progress and assignee: %v", err)
	}
	var result struct {
		Items []struct {
			ID              string     `json:"id"`
			Status          string     `json:"status"`
			CompletedAt     *time.Time `json:"completedAt"`
			ResponsibleUser *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"responsibleUser"`
		} `json:"items"`
		Progress struct {
			Total      int `json:"total"`
			Completed  int `json:"completed"`
			Percentage int `json:"percentage"`
		} `json:"progress"`
	}
	if err := json.Unmarshal(updated, &result); err != nil {
		t.Fatalf("decode updated checklist: %v", err)
	}
	if result.Progress.Total != 57 || result.Progress.Completed != 1 || result.Progress.Percentage != 2 {
		t.Fatalf("checklist progress calculation mismatch: %+v", result.Progress)
	}
	for _, item := range result.Items {
		if item.ID == custom.ID {
			if item.Status != "CONCLUIDO" || item.CompletedAt == nil || item.ResponsibleUser == nil ||
				item.ResponsibleUser.ID != userID || item.ResponsibleUser.Name != userName {
				t.Fatalf("checklist assignee relation mismatch: %+v", item)
			}
		}
	}
	inProgress, err := checklists.UpdateItem(ctx, custom.ID, model.ChecklistItemUpdateInput{
		Status: model.Optional[string]{Set: true, Value: "EM_ANDAMENTO"},
	})
	if err != nil {
		t.Fatalf("reopen checklist item: %v", err)
	}
	var reopenedChecklistItem struct {
		Status      string     `json:"status"`
		CompletedAt *time.Time `json:"completedAt"`
	}
	if err := json.Unmarshal(inProgress, &reopenedChecklistItem); err != nil ||
		reopenedChecklistItem.Status != "EM_ANDAMENTO" || reopenedChecklistItem.CompletedAt != nil {
		t.Fatalf("checklist completion timestamp was not cleared: item=%s err=%v", inProgress, err)
	}
	if _, err := checklists.UpdateItem(ctx, custom.ID, model.ChecklistItemUpdateInput{
		Status: model.Optional[string]{Set: true, Value: "CONCLUIDO"},
	}); err != nil {
		t.Fatalf("restore completed checklist item: %v", err)
	}
}

func verifyPhaseEightRegularization(t *testing.T, ctx context.Context, pool *pgxpool.Pool, propertyID, userID, userName string) {
	t.Helper()
	regularizations := repository.NewRegularizationRepository(pool)
	initial, err := regularizations.FindForProperty(ctx, propertyID)
	if err != nil || string(initial) != "null" {
		t.Fatalf("regularization should initially be null: result=%s err=%v", initial, err)
	}
	emptyTasks, err := regularizations.FindTasksForProperty(ctx, propertyID)
	if err != nil || string(emptyTasks) != "[]" {
		t.Fatalf("tasks should initially be empty: result=%s err=%v", emptyTasks, err)
	}
	startedAt := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	created, err := regularizations.CreateForProperty(ctx, propertyID, model.RegularizationInput{
		Status:    model.Optional[string]{Set: true, Value: "IN_PROGRESS"},
		StartedAt: model.Optional[time.Time]{Set: true, Value: startedAt},
		Notes:     model.Optional[string]{Set: true, Value: "Acompanhar cartório"},
	})
	if err != nil {
		t.Fatalf("create regularization: %v", err)
	}
	var regularization struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Tasks  []struct {
			Title     string `json:"title"`
			SortOrder int    `json:"sortOrder"`
			Status    string `json:"status"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal(created, &regularization); err != nil || len(regularization.Tasks) != 14 {
		t.Fatalf("regularization defaults mismatch: count=%d err=%v", len(regularization.Tasks), err)
	}
	if regularization.Status != "IN_PROGRESS" {
		t.Fatalf("regularization initial status mismatch: %q", regularization.Status)
	}
	customTask, err := regularizations.AddTask(ctx, propertyID, model.RegularizationTaskCreateInput{
		Category:          model.Optional[string]{Set: true, Value: "CARTORIO"},
		Title:             model.Optional[string]{Set: true, Value: "Solicitar certidão atualizada"},
		Responsible:       model.Optional[string]{Set: true, Value: "Comprador"},
		ResponsibleUserID: model.Optional[string]{Set: true, Value: userID},
		Cost:              model.Optional[string]{Set: true, Value: "125.50"},
		Notes:             model.Optional[string]{Set: true, Value: "Protocolo inicial"},
	})
	if err != nil {
		t.Fatalf("create custom regularization task: %v", err)
	}
	var custom struct {
		ID        string `json:"id"`
		Cost      string `json:"cost"`
		SortOrder int    `json:"sortOrder"`
	}
	if err := json.Unmarshal(customTask, &custom); err != nil ||
		custom.Cost != "125.5" || custom.SortOrder != 14 {
		t.Fatalf("custom regularization task mismatch: task=%s err=%v", customTask, err)
	}
	completedTask, err := regularizations.UpdateTask(ctx, custom.ID, model.RegularizationTaskUpdateInput{
		Status: model.Optional[string]{Set: true, Value: "COMPLETED"},
	})
	if err != nil {
		t.Fatalf("complete regularization task: %v", err)
	}
	var updatedTask struct {
		Status      string     `json:"status"`
		CompletedAt *time.Time `json:"completedAt"`
	}
	if err := json.Unmarshal(completedTask, &updatedTask); err != nil ||
		updatedTask.Status != "COMPLETED" || updatedTask.CompletedAt == nil {
		t.Fatalf("task completion transition mismatch: task=%s err=%v", completedTask, err)
	}
	blockedTask, err := regularizations.UpdateTask(ctx, custom.ID, model.RegularizationTaskUpdateInput{
		Status: model.Optional[string]{Set: true, Value: "BLOCKED"},
	})
	if err != nil {
		t.Fatalf("block regularization task: %v", err)
	}
	if err := json.Unmarshal(blockedTask, &updatedTask); err != nil ||
		updatedTask.Status != "BLOCKED" || updatedTask.CompletedAt != nil {
		t.Fatalf("non-completed task transition did not clear completedAt: task=%s err=%v", blockedTask, err)
	}
	if _, err := regularizations.UpdateTask(ctx, custom.ID, model.RegularizationTaskUpdateInput{
		Status: model.Optional[string]{Set: true, Value: "COMPLETED"},
	}); err != nil {
		t.Fatalf("restore completed regularization task: %v", err)
	}

	completedAt := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	if _, err := regularizations.Update(ctx, regularization.ID, model.RegularizationInput{
		Status:      model.Optional[string]{Set: true, Value: "COMPLETED"},
		CompletedAt: model.Optional[time.Time]{Set: true, Value: completedAt},
	}); err != nil {
		t.Fatalf("complete regularization: %v", err)
	}
	reconciled, err := regularizations.CreateForProperty(ctx, propertyID, model.RegularizationInput{
		Notes: model.Optional[string]{Set: true, Value: "Atualização sem remover tarefas"},
	})
	if err != nil {
		t.Fatalf("reconcile regularization defaults: %v", err)
	}
	if err := json.Unmarshal(reconciled, &regularization); err != nil ||
		len(regularization.Tasks) != 15 || regularization.Tasks[0].Status != "PENDING" ||
		regularization.Status != "COMPLETED" {
		t.Fatalf("regularization reconciliation changed existing tasks/state: count=%d status=%s err=%v",
			len(regularization.Tasks), regularization.Status, err)
	}
	listed, err := regularizations.FindTasksForProperty(ctx, propertyID)
	if err != nil {
		t.Fatalf("list regularization tasks: %v", err)
	}
	var taskRows []struct {
		ID              string `json:"id"`
		ResponsibleUser *struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"responsibleUser"`
	}
	if err := json.Unmarshal(listed, &taskRows); err != nil {
		t.Fatalf("decode regularization task relations: %v", err)
	}
	for _, task := range taskRows {
		if task.ID == custom.ID && (task.ResponsibleUser == nil ||
			task.ResponsibleUser.ID != userID || task.ResponsibleUser.Name != userName) {
			t.Fatalf("regularization responsible-user relation mismatch: %+v", task)
		}
	}
}

func verifyPhaseEightPossession(t *testing.T, ctx context.Context, pool *pgxpool.Pool, propertyID string) {
	t.Helper()
	possessions := repository.NewPossessionRepository(pool)
	initial, err := possessions.FindForProperty(ctx, propertyID)
	if err != nil || string(initial) != "null" {
		t.Fatalf("possession should initially be null: result=%s err=%v", initial, err)
	}
	created, err := possessions.CreateForProperty(ctx, propertyID, model.PossessionInput{
		Status:           model.Optional[string]{Set: true, Value: "PENDING"},
		OccupationStatus: model.Optional[string]{Set: true, Value: "OCCUPIED"},
		Notes:            model.Optional[string]{Set: true, Value: "Imóvel ocupado"},
	})
	if err != nil {
		t.Fatalf("create possession record: %v", err)
	}
	var possession struct {
		ID    string  `json:"id"`
		Alert *string `json:"alert"`
	}
	if err := json.Unmarshal(created, &possession); err != nil || possession.Alert == nil ||
		*possession.Alert != "Imóvel ocupado. Avaliar procedimento com advogado especializado." {
		t.Fatalf("occupied possession alert mismatch: response=%s err=%v", created, err)
	}
	keyDate := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	updated, err := possessions.Update(ctx, possession.ID, model.PossessionInput{
		Status:           model.Optional[string]{Set: true, Value: "TAKEN"},
		OccupationStatus: model.Optional[string]{Set: true, Value: "VACANT"},
		KeyReceivedDate:  model.Optional[time.Time]{Set: true, Value: keyDate},
	})
	if err != nil {
		t.Fatalf("update possession transition: %v", err)
	}
	var updatedPossession struct {
		Status           string     `json:"status"`
		OccupationStatus string     `json:"occupationStatus"`
		KeyReceivedDate  *time.Time `json:"keyReceivedDate"`
		Alert            *string    `json:"alert"`
	}
	if err := json.Unmarshal(updated, &updatedPossession); err != nil ||
		updatedPossession.Status != "TAKEN" || updatedPossession.OccupationStatus != "VACANT" ||
		updatedPossession.KeyReceivedDate == nil || !updatedPossession.KeyReceivedDate.Equal(keyDate) ||
		updatedPossession.Alert != nil {
		t.Fatalf("possession update mismatch: response=%s err=%v", updated, err)
	}
}

func verifyPhaseEightActiveAssignees(t *testing.T, ctx context.Context, pool *pgxpool.Pool, propertyID string) {
	t.Helper()
	user, err := repository.NewUserRepository(pool).Create(ctx, repository.CreateUserParams{
		Name:         "Inactive Phase Eight User",
		Email:        fmt.Sprintf("phase8-inactive-%s@example.test", uuid.NewString()),
		PasswordHash: "integration-only-hash",
	})
	if err != nil {
		t.Fatalf("create inactive phase eight user: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, "DELETE FROM users WHERE id = $1", user.ID); err != nil {
			t.Errorf("remove inactive phase eight user: %v", err)
		}
	})
	if _, err := pool.Exec(ctx, "UPDATE users SET active = false WHERE id = $1", user.ID); err != nil {
		t.Fatalf("deactivate phase eight test user: %v", err)
	}
	checklists := repository.NewChecklistRepository(pool)
	_, err = checklists.AddItem(ctx, propertyID, model.ChecklistItemCreateInput{
		Phase:             model.Optional[string]{Set: true, Value: "PERSONALIZADO"},
		Stage:             model.Optional[string]{Set: true, Value: "Teste"},
		Task:              model.Optional[string]{Set: true, Value: "Atribuição inválida"},
		ResponsibleUserID: model.Optional[string]{Set: true, Value: user.ID},
	})
	if !errors.Is(err, repository.ErrActiveUserNotFound) {
		t.Fatalf("inactive checklist assignee should be rejected, got %v", err)
	}
	regularizations := repository.NewRegularizationRepository(pool)
	_, err = regularizations.AddTask(ctx, propertyID, model.RegularizationTaskCreateInput{
		Title:             model.Optional[string]{Set: true, Value: "Atribuição inválida"},
		ResponsibleUserID: model.Optional[string]{Set: true, Value: user.ID},
	})
	if !errors.Is(err, repository.ErrActiveUserNotFound) {
		t.Fatalf("inactive regularization assignee should be rejected, got %v", err)
	}
}

func verifyPhaseEightUserRelationDeletion(t *testing.T, ctx context.Context, pool *pgxpool.Pool, propertyID, userID string) {
	t.Helper()
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", userID); err != nil {
		t.Fatalf("delete related phase eight user: %v", err)
	}
	var eventUserID, checklistUserID, taskUserID *string
	if err := pool.QueryRow(ctx, `
		SELECT user_id FROM property_events
		WHERE property_id = $1 AND type = 'NOTE'
	`, propertyID).Scan(&eventUserID); err != nil {
		t.Fatalf("read event actor after user deletion: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT responsible_user_id FROM checklist_items i
		JOIN property_checklists c ON c.id = i.checklist_id
		WHERE c.property_id = $1 AND i.task = 'Validar matrícula'
	`, propertyID).Scan(&checklistUserID); err != nil {
		t.Fatalf("read checklist assignee after user deletion: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT responsible_user_id FROM regularization_tasks t
		JOIN property_regularizations r ON r.id = t.regularization_id
		WHERE r.property_id = $1 AND t.title = 'Solicitar certidão atualizada'
	`, propertyID).Scan(&taskUserID); err != nil {
		t.Fatalf("read regularization assignee after user deletion: %v", err)
	}
	if eventUserID != nil || checklistUserID != nil || taskUserID != nil {
		t.Fatalf("user relation deletion did not set references to null: event=%v checklist=%v task=%v",
			eventUserID, checklistUserID, taskUserID)
	}
}
