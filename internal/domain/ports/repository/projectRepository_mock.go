package repository

import (
	"github.com/apenella/ransidble/internal/domain/core/entity"
	"github.com/stretchr/testify/mock"
)

// MockProjectRepository represents a mock object of the project repository
type MockProjectRepository struct {
	mock.Mock
}

// Ensure MockProjectRepository implements the ProjectRepository interface
var _ ProjectRepository = (*MockProjectRepository)(nil)

// NewMockProjectRepository creates a new mock project repository
func NewMockProjectRepository() *MockProjectRepository {
	return &MockProjectRepository{}
}

// Find mock method to find a project by ID
func (m *MockProjectRepository) Find(id string) (*entity.Project, error) {
	var project *entity.Project
	args := m.Called(id)

	if args.Get(0) == nil {
		project = nil
	} else {
		project = args.Get(0).(*entity.Project)
	}

	return project, args.Error(1)
}

// FindV2 mock method to find projects by ID
func (m *MockProjectRepository) FindV2(id string) ([]*entity.Project, error) {
	var project []*entity.Project
	args := m.Called(id)

	if args.Get(0) == nil {
		project = nil
	} else {
		project = args.Get(0).([]*entity.Project)
	}

	return project, args.Error(1)
}

// FindVersion mock method to find a project by ID and version
func (m *MockProjectRepository) FindVersion(id, version string) (*entity.Project, error) {
	var project *entity.Project
	args := m.Called(id, version)

	if args.Get(0) == nil {
		project = nil
	} else {
		project = args.Get(0).(*entity.Project)
	}

	return project, args.Error(1)
}

// FindLatestUploadedVersion mock method to find the most recently stored project version by ID
func (m *MockProjectRepository) FindLatestUploadedVersion(id string) (*entity.Project, error) {
	var project *entity.Project
	args := m.Called(id)

	if args.Get(0) == nil {
		project = nil
	} else {
		project = args.Get(0).(*entity.Project)
	}

	return project, args.Error(1)
}

// FindAll mock method to find all projects
func (m *MockProjectRepository) FindAll() ([]*entity.Project, error) {
	var projects []*entity.Project

	args := m.Called()

	if args.Get(0) == nil {
		projects = nil
	} else {
		projects = args.Get(0).([]*entity.Project)
	}

	return projects, args.Error(1)
}

// Store mock method to store a project version
func (m *MockProjectRepository) Store(id, version string, project *entity.Project) error {
	args := m.Called(id, version, project)
	return args.Error(0)
}

// SafeStore mock method to store a project version if it does not exist yet
func (m *MockProjectRepository) SafeStore(id, version string, project *entity.Project) error {
	args := m.Called(id, version, project)
	return args.Error(0)
}

// Delete mock method to delete a project by ID
func (m *MockProjectRepository) Delete(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

// DeleteVersion mock method to delete a project version by ID and version
func (m *MockProjectRepository) DeleteVersion(id, version string) error {
	args := m.Called(id, version)
	return args.Error(0)
}
