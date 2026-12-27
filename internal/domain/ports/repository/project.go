package repository

import (
	"io"

	"github.com/apenella/ransidble/internal/domain/core/entity"
)

// ProjectRepositoryFactory represents the component to create a ProjectRepository
type ProjectRepositoryFactory interface {
	Get(projectType string) ProjectRepository
}

// ProjectRepository represents a repository to manage projects
//
// Projects are versioned: a project id may have several versions stored
// (see entity.FallbackVersion). Find returns the fallback ("latest")
// version for backwards compatibility, FindV2 returns every stored
// version, and FindVersion returns one specific version (the fallback
// version when version is empty). FindLatestUploadedVersion is distinct:
// it returns the most recently stored version (maximum record
// CreatedAt, tie-broken by the lexicographically greatest label), not
// the version literally labelled "latest". Store writes (creating or overwriting)
// a version, SafeStore writes only if that (id, version) does not exist
// yet. Delete removes the whole record-set for a project id, while
// DeleteVersion removes only one version from it. The explicit version
// parameter is authoritative and is synced onto project.Version by
// implementations.
type ProjectRepository interface {
	Find(id string) (*entity.Project, error)
	FindV2(id string) ([]*entity.Project, error)
	FindVersion(id, version string) (*entity.Project, error)
	// FindLatestUploadedVersion returns the most recently stored version of a
	// project: the version whose record has the maximum CreatedAt, tie-broken
	// by the lexicographically greatest version label. It is NOT the version
	// literally labelled "latest" (that is Find / FindVersion(id, "latest")).
	FindLatestUploadedVersion(id string) (*entity.Project, error)
	FindAll() ([]*entity.Project, error)
	Delete(id string) error
	DeleteVersion(id, version string) error
	Store(id, version string, project *entity.Project) error
	SafeStore(id, version string, project *entity.Project) error
}

// SourceCodeFetcher represents the component to fetch a project from a repository
type SourceCodeFetcher interface {
	Fetch(project *entity.Project, destination string) error
}

// SourceCodeFetchFactory represents the component to create a SourceCodeFetcher
type SourceCodeFetchFactory interface {
	Get(projectType string) SourceCodeFetcher
}

// SourceCodeStorer represents the component to save a project in a storage
type SourceCodeStorer interface {
	Store(project *entity.Project, file io.Reader) error
	Delete(project *entity.Project) error
}

// SourceCodeStorageFactory represents the component to create a SourceCodeStorer
type SourceCodeStorageFactory interface {
	Get(projectType string) SourceCodeStorer
}

// Unpacker represents the component to archive and unarchive projects before executing tasks
type Unpacker interface {
	Unpack(project *entity.Project, workingDir string) error
}

// SourceCodeUnpacker represents the component to unpack a project
type SourceCodeUnpacker interface {
	Unpack(project *entity.Project, destination string) error
}

// SourceCodeUnpackFactory represents the component to create a SourceCodeUnpacker
type SourceCodeUnpackFactory interface {
	Get(projectType string) SourceCodeUnpacker
}

// SourceCodeTarExtractorer represents the component to extract a tar file
type SourceCodeTarExtractorer interface {
	Extract(reader io.Reader, destination string) error
}
