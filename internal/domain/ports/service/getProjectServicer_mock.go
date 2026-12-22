package service

import (
	"github.com/apenella/ransidble/internal/domain/core/entity"
	"github.com/stretchr/testify/mock"
)

// MockGetProjectService struct to mock GetProjectService
type MockGetProjectService struct {
	mock.Mock
}

// Ensure MockGetProjectService implements the GetProjectServicer interface
var _ GetProjectServicer = (*MockGetProjectService)(nil)

// NewMockGetProjectService creates a new MockGetProjectService
func NewMockGetProjectService() *MockGetProjectService {
	return &MockGetProjectService{}
}

// GetProject method to get a project
func (m *MockGetProjectService) GetProject(id string) ([]*entity.Project, error) {
	var projects []*entity.Project
	args := m.Called(id)

	if args.Get(0) == nil {
		projects = nil
	} else {
		projects = args.Get(0).([]*entity.Project)
	}

	return projects, args.Error(1)
}

// GetProjectsList method to get a list of projects
func (m *MockGetProjectService) GetProjectsList() ([]*entity.Project, error) {
	var projects []*entity.Project
	args := m.Called()

	if args.Get(0) == nil {
		projects = nil
	} else {
		projects = args.Get(0).([]*entity.Project)
	}

	return projects, args.Error(1)
}

// GetProjectVersion method to get a project version
func (m *MockGetProjectService) GetProjectVersion(id, version string) (*entity.Project, error) {
	var project *entity.Project
	args := m.Called(id, version)

	if args.Get(0) == nil {
		project = nil
	} else {
		project = args.Get(0).(*entity.Project)
	}

	return project, args.Error(1)
}
