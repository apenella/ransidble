package task

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGenerateID(t *testing.T) {
	// This test ensures that the GenerateID function returns a valid UUID
	t.Run("Testing the GenerateID function", func(t *testing.T) {
		t.Parallel()
		t.Log("Testing the GenerateID function")

		s := &CreateTaskAnsiblePlaybookService{}

		id := s.GenerateID()
		assert.NotEmpty(t, id)

		_, err := uuid.Parse(id)
		assert.Nil(t, err, fmt.Sprintf("unexpected error: %v", err))
	})
}

func TestRun(t *testing.T) {
	tests := []struct {
		desc              string
		err               error
		service           *CreateTaskAnsiblePlaybookService
		task              *entity.Task
		arrangeFunc       func(*testing.T, *CreateTaskAnsiblePlaybookService)
		assertFindVersion bool
		assertFindLatestUploadedVersion bool
		assertNoStoreOrExecute          bool
	}{
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having a nil executor",
			err:  ErrExecutorNotInitialized,
			service: NewCreateTaskAnsiblePlaybookService(
				nil,
				nil,
				nil,
				logger.NewFakeLogger(),
			),
			task:        &entity.Task{},
			arrangeFunc: nil,
		},
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having a nil task repository",
			err:  ErrTaskRepositoryNotInitialized,
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				nil,
				nil,
				logger.NewFakeLogger(),
			),
			task:        &entity.Task{},
			arrangeFunc: nil,
		},
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having a nil project repository",
			err:  ErrProjectRepositoryNotInitialized,
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				nil,
				logger.NewFakeLogger(),
			),
			task:        &entity.Task{},
			arrangeFunc: nil,
		},
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having a nil task",
			err:  ErrTaskNotProvided,
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task:        nil,
			arrangeFunc: nil,
		},
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having a nil project id",
			err:  domainerror.NewProjectNotProvidedError(ErrProjectNotProvided),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ProjectID: "",
			},
			arrangeFunc: nil,
		},
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having an error on find project into the repository",
			err:  domainerror.NewProjectNotFoundError(ErrFindingProject),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ProjectID:      "project-id",
				ProjectVersion: "v1.0.0",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "v1.0.0").Return(nil, errors.New("error finding project"))
			},
		},
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having an error on store the task into the repository",
			err:  fmt.Errorf("%s: %w", ErrorStoreTask, errors.New("error storing task")),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ID:             "task-id",
				Status:         "PENDING",
				Parameters:     &entity.AnsiblePlaybookParameters{},
				Command:        "ansible-playbook",
				ProjectID:      "project-id",
				ProjectVersion: "v1.0.0",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "v1.0.0").Return(&entity.Project{
					Name:      "project-id",
					Reference: "project-id",
					Format:    "plain",
					Storage:   "local",
				}, nil)
				service.taskRepository.(*repository.MockTaskRepository).On("SafeStore", "task-id", &entity.Task{
					ID:             "task-id",
					Status:         "PENDING",
					Parameters:     &entity.AnsiblePlaybookParameters{},
					Command:        "ansible-playbook",
					ProjectID:      "project-id",
					ProjectVersion: "v1.0.0",
				}).Return(errors.New("error storing task"))
			},
		},
		{
			desc: "Testing error running a task on the CreateTaskAnsiblePlaybookService having an error on execute the task",
			err:  fmt.Errorf("%s: %w", ErrorExecuteTask, errors.New("error executing task")),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ID:             "task-id",
				Status:         "PENDING",
				Parameters:     &entity.AnsiblePlaybookParameters{},
				Command:        "ansible-playbook",
				ProjectID:      "project-id",
				ProjectVersion: "v1.0.0",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "v1.0.0").Return(&entity.Project{
					Name:      "project-id",
					Reference: "project-id",
					Format:    "plain",
					Storage:   "local",
				}, nil)
				service.taskRepository.(*repository.MockTaskRepository).On("SafeStore", "task-id", &entity.Task{
					ID:             "task-id",
					Status:         "PENDING",
					Parameters:     &entity.AnsiblePlaybookParameters{},
					Command:        "ansible-playbook",
					ProjectID:      "project-id",
					ProjectVersion: "v1.0.0",
				}).Return(nil)
				service.executor.(*repository.MockTaskExecutor).On("Execute", &entity.Task{
					ID:             "task-id",
					Status:         "PENDING",
					Parameters:     &entity.AnsiblePlaybookParameters{},
					Command:        "ansible-playbook",
					ProjectID:      "project-id",
					ProjectVersion: "v1.0.0",
				}).Return(errors.New("error executing task"))
			},
		},
		{
			desc: "Testing error running a task having an empty project version and the latest-uploaded lookup returns a not-found error",
			err:  domainerror.NewProjectNotFoundError(ErrFindingProject),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ProjectID: "project-id",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindLatestUploadedVersion", "project-id").Return(nil, fmt.Errorf("wrapped: %w", domainerror.ErrProjectNotFound))
			},
			assertFindLatestUploadedVersion: true,
			assertNoStoreOrExecute:          true,
		},
		{
			desc: "Testing error running a task having an empty project version and the latest-uploaded lookup returns nil without error",
			err:  domainerror.NewProjectNotFoundError(ErrFindingProject),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ProjectID: "project-id",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindLatestUploadedVersion", "project-id").Return(nil, nil)
			},
			assertFindLatestUploadedVersion: true,
			assertNoStoreOrExecute:          true,
		},
		{
			desc: "Testing error running a task having an empty project version and the latest-uploaded lookup returns an empty version",
			err:  domainerror.NewProjectNotFoundError(ErrFindingProject),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ProjectID: "project-id",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindLatestUploadedVersion", "project-id").Return(&entity.Project{Name: "project-id"}, nil)
			},
			assertFindLatestUploadedVersion: true,
			assertNoStoreOrExecute:          true,
		},
		{
			desc: "Testing error running a task having an invalid project version ..evil",
			err:  domainerror.NewProjectVersionNotProvidedError(fmt.Errorf("invalid project version: ..evil")),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ProjectID:      "project-id",
				ProjectVersion: "..evil",
			},
			arrangeFunc: nil,
		},
		{
			desc: "Testing error running a task having an invalid project version -bad",
			err:  domainerror.NewProjectVersionNotProvidedError(fmt.Errorf("invalid project version: -bad")),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ProjectID:      "project-id",
				ProjectVersion: "-bad",
			},
			arrangeFunc: nil,
		},
		{
			desc: "Testing success running a task on the CreateTaskAnsiblePlaybookService",
			err:  errors.New(""),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ID:             "task-id",
				Status:         "PENDING",
				Parameters:     &entity.AnsiblePlaybookParameters{},
				Command:        "ansible-playbook",
				ProjectID:      "project-id",
				ProjectVersion: "v1.0.0",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "v1.0.0").Return(&entity.Project{
					Name:      "project-id",
					Reference: "project-id",
					Format:    "plain",
					Storage:   "local",
				}, nil)
				service.taskRepository.(*repository.MockTaskRepository).On("SafeStore", "task-id", &entity.Task{
					ID:             "task-id",
					Status:         "PENDING",
					Parameters:     &entity.AnsiblePlaybookParameters{},
					Command:        "ansible-playbook",
					ProjectID:      "project-id",
					ProjectVersion: "v1.0.0",
				}).Return(nil)
				service.executor.(*repository.MockTaskExecutor).On("Execute", &entity.Task{
					ID:             "task-id",
					Status:         "PENDING",
					Parameters:     &entity.AnsiblePlaybookParameters{},
					Command:        "ansible-playbook",
					ProjectID:      "project-id",
					ProjectVersion: "v1.0.0",
				}).Return(nil)
			},
			assertFindVersion: true,
		},
		{
			desc: "Testing success running a task having an empty project version resolving to the latest uploaded version pinned before store and execute",
			err:  errors.New(""),
			service: NewCreateTaskAnsiblePlaybookService(
				repository.NewMockTaskExecutor(),
				repository.NewMockTaskRepository(),
				repository.NewMockProjectRepository(),
				logger.NewFakeLogger(),
			),
			task: &entity.Task{
				ID:             "task-id",
				Status:         "PENDING",
				Parameters:     &entity.AnsiblePlaybookParameters{},
				Command:        "ansible-playbook",
				ProjectID:      "project-id",
				ProjectVersion: "",
			},
			arrangeFunc: func(t *testing.T, service *CreateTaskAnsiblePlaybookService) {
				service.projectRepository.(*repository.MockProjectRepository).On("FindLatestUploadedVersion", "project-id").Return(&entity.Project{
					Name:      "project-id",
					Reference: "project-id",
					Format:    "plain",
					Storage:   "local",
					Version:   "1.5.0",
				}, nil)
				service.projectRepository.(*repository.MockProjectRepository).On("FindVersion", "project-id", "1.5.0").Return(&entity.Project{
					Name:      "project-id",
					Reference: "project-id",
					Format:    "plain",
					Storage:   "local",
					Version:   "1.5.0",
				}, nil)
				service.taskRepository.(*repository.MockTaskRepository).On("SafeStore", "task-id", &entity.Task{
					ID:             "task-id",
					Status:         "PENDING",
					Parameters:     &entity.AnsiblePlaybookParameters{},
					Command:        "ansible-playbook",
					ProjectID:      "project-id",
					ProjectVersion: "1.5.0",
				}).Return(nil)
				service.executor.(*repository.MockTaskExecutor).On("Execute", &entity.Task{
					ID:             "task-id",
					Status:         "PENDING",
					Parameters:     &entity.AnsiblePlaybookParameters{},
					Command:        "ansible-playbook",
					ProjectID:      "project-id",
					ProjectVersion: "1.5.0",
				}).Return(nil)
			},
			assertFindLatestUploadedVersion: true,
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()
			t.Log(test.desc)

			if test.arrangeFunc != nil {
				test.arrangeFunc(t, test.service)
			}

			err := test.service.Run(context.TODO(), test.task)
			if err != nil {
				assert.Equal(t, test.err, err)
			}
			if mockRepo, ok := test.service.projectRepository.(*repository.MockProjectRepository); ok && mockRepo != nil {
				mockRepo.AssertNotCalled(t, "Find", mock.Anything)
				if test.assertFindLatestUploadedVersion {
					mockRepo.AssertCalled(t, "FindLatestUploadedVersion", "project-id")
				} else {
					mockRepo.AssertNotCalled(t, "FindLatestUploadedVersion", mock.Anything)
				}
				if test.assertFindVersion {
					mockRepo.AssertCalled(t, "FindVersion", "project-id", "v1.0.0")
				}
			}
			if test.assertNoStoreOrExecute {
				if taskRepo, ok := test.service.taskRepository.(*repository.MockTaskRepository); ok && taskRepo != nil {
					taskRepo.AssertNotCalled(t, "SafeStore", mock.Anything, mock.Anything)
				}
				if exec, ok := test.service.executor.(*repository.MockTaskExecutor); ok && exec != nil {
					exec.AssertNotCalled(t, "Execute", mock.Anything)
				}
			}
		})
	}
}
