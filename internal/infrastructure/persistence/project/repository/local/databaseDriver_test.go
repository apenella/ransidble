package local

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

func TestFind(t *testing.T) {
	// Arrange
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "read")
	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc     string
		id       string
		driver   *DatabaseDriver
		expected *entity.Project
		err      string
	}{
		{
			desc:   "Testing finding a valid project returns the latest version",
			id:     "project",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "latest",
			},
		},
		{
			desc:     "Testing error finding a project that does not exist",
			id:       "notfound",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      ErrReadingRecordNotFound,
		},
		{
			desc:     "Testing error finding a project when id is not provided",
			id:       "",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      ErrProjectIDIsNotProvided,
		},
		{
			desc:     "Testing error finding a project when filesystem is not initialized",
			id:       "project",
			driver:   NewDatabaseDriver(nil, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      ErrFilesystemNotInitialized,
		},
		{
			desc:     "Testing error finding a project when database path is not initialized",
			id:       "project",
			driver:   NewDatabaseDriver(fs, "", logger.NewFakeLogger()),
			expected: nil,
			err:      ErrRepositoryPathNotInitialized,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Act
			result, err := test.driver.Find(test.id)

			// Assert
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.expected, result)
			}
		})
	}
}

func TestFindV2(t *testing.T) {
	// Arrange
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "read")
	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc     string
		id       string
		driver   *DatabaseDriver
		expected []*entity.Project
		err      string
	}{
		{
			desc:   "Testing finding all versions of a project sorted by version",
			id:     "project",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: []*entity.Project{
				{Format: "plain", Name: "project-1", Reference: "test/projects/project-1", Storage: "local", Version: "latest"},
				{Format: "plain", Name: "project-1", Reference: "test/projects/project-1", Storage: "local", Version: "v1.0.0"},
			},
		},
		{
			desc:     "Testing error finding versions of a project that does not exist",
			id:       "notfound",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      ErrReadingRecordNotFound,
		},
		{
			desc:     "Testing error finding versions when id is not provided",
			id:       "",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      ErrProjectIDIsNotProvided,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Act
			result, err := test.driver.FindV2(test.id)

			// Assert
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.expected, result)
			}
		})
	}
}

func TestFindVersion(t *testing.T) {
	// Arrange
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "read")
	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc           string
		id             string
		version        string
		driver         *DatabaseDriver
		expected       *entity.Project
		err            string
		expectNotFound bool
	}{
		{
			desc:    "Testing finding a specific version of a project",
			id:      "project",
			version: "v1.0.0",
			driver:  NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "v1.0.0",
			},
		},
		{
			desc:    "Testing finding a project with empty version returns latest",
			id:      "project",
			version: "",
			driver:  NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "latest",
			},
		},
		{
			desc:           "Testing error finding a version that does not exist does not panic",
			id:             "project",
			version:        "v9.9.9",
			driver:         NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected:       nil,
			err:            ErrProjectVersionNotFound,
			expectNotFound: true,
		},
		{
			desc:           "Testing error finding a version of a project that does not exist",
			id:             "notfound",
			version:        "v1.0.0",
			driver:         NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected:       nil,
			err:            ErrReadingRecordNotFound,
			expectNotFound: true,
		},
		{
			desc:           "Testing error finding a version when id is not provided is not a not-found error",
			id:             "",
			version:        "v1.0.0",
			driver:         NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected:       nil,
			err:            ErrProjectIDIsNotProvided,
			expectNotFound: false,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Act
			result, err := test.driver.FindVersion(test.id, test.version)

			// Assert
			assert.Equal(t, test.expectNotFound, errors.Is(err, domainerror.ErrProjectNotFound))
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.expected, result)
			}
		})
	}
}

func TestFindLatestUploadedVersion(t *testing.T) {
	// Arrange
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "find-latest-uploaded")
	readPath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "read")
	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc           string
		id             string
		driver         *DatabaseDriver
		expected       *entity.Project
		err            string
		expectNotFound bool
		loop           int
	}{
		{
			desc:   "Testing finding the latest uploaded version returns the last uploaded 1.5.0",
			id:     "project-latest-uploaded",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "1.5.0",
			},
		},
		{
			desc:   "Testing finding the latest uploaded version breaks ties by the lexicographically greatest label deterministically",
			id:     "project-tie",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "2.0.0",
			},
			loop: 50,
		},
		{
			desc:   "Testing finding the latest uploaded version with all zero timestamps breaks ties lexicographically",
			id:     "project-zero-ts",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "2.0.0",
			},
		},
		{
			desc:   "Testing finding the latest uploaded version prefers a real timestamp over a zero timestamp",
			id:     "project-mixed-ts",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "1.0.0",
			},
		},
		{
			desc:           "Testing error finding the latest uploaded version of an empty record-set is not found",
			id:             "project-empty",
			driver:         NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected:       nil,
			err:            ErrProjectVersionNotFound,
			expectNotFound: true,
		},
		{
			desc:           "Testing error finding the latest uploaded version of a project that does not exist is not found",
			id:             "notfound",
			driver:         NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected:       nil,
			err:            ErrReadingRecordNotFound,
			expectNotFound: true,
		},
		{
			desc:           "Testing error finding the latest uploaded version when id is not provided is not a not-found error",
			id:             "",
			driver:         NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected:       nil,
			err:            ErrProjectIDIsNotProvided,
			expectNotFound: false,
		},
		{
			desc:   "Testing finding the latest uploaded version on the read fixture returns the tie-break winner while literal latest stays distinct",
			id:     "project",
			driver: NewDatabaseDriver(fs, readPath, logger.NewFakeLogger()),
			expected: &entity.Project{
				Format:    "plain",
				Name:      "project-1",
				Reference: "test/projects/project-1",
				Storage:   "local",
				Version:   "v1.0.0",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Act
			iterations := test.loop
			if iterations == 0 {
				iterations = 1
			}
			for i := 0; i < iterations; i++ {
				result, err := test.driver.FindLatestUploadedVersion(test.id)

				// Assert
				assert.Equal(t, test.expectNotFound, errors.Is(err, domainerror.ErrProjectNotFound))
				if test.err != "" {
					assert.Error(t, err)
					assert.Contains(t, err.Error(), test.err)
					assert.Nil(t, result)
				} else {
					assert.NoError(t, err)
					assert.Equal(t, test.expected, result)
				}
			}
		})
	}

	// AC6 regression: literal latest lookup is unchanged on the read fixture.
	t.Run("Testing literal latest lookup remains unchanged alongside latest-uploaded", func(t *testing.T) {
		// Arrange
		driver := NewDatabaseDriver(fs, readPath, logger.NewFakeLogger())

		// Act
		found, errFind := driver.Find("project")
		latest, errLatest := driver.FindVersion("project", "latest")
		uploaded, errUploaded := driver.FindLatestUploadedVersion("project")

		// Assert
		assert.NoError(t, errFind)
		assert.Equal(t, "latest", found.Version)
		assert.NoError(t, errLatest)
		assert.Equal(t, "latest", latest.Version)
		assert.NoError(t, errUploaded)
		assert.Equal(t, "v1.0.0", uploaded.Version)
	})

	t.Run("Testing after each SafeStore the latest uploaded version is the just-uploaded one", func(t *testing.T) {
		// Arrange
		driver := newMemDriver(t)

		// Act & Assert
		for _, version := range []string{"1.0.0", "2.0.0", "1.5.0"} {
			assert.NoError(t, driver.SafeStore("project-1", version, &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))
			project, err := driver.FindLatestUploadedVersion("project-1")
			assert.NoError(t, err)
			assert.Equal(t, version, project.Version)
		}
	})

	t.Run("Testing deleting the latest uploaded version falls back to the previous and deleting the last returns not found", func(t *testing.T) {
		// Arrange
		driver := newMemDriver(t)
		assert.NoError(t, driver.SafeStore("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))
		assert.NoError(t, driver.SafeStore("project-1", "v2.0.0", &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))

		// Act
		assert.NoError(t, driver.DeleteVersion("project-1", "v2.0.0"))
		project, err := driver.FindLatestUploadedVersion("project-1")

		// Assert
		assert.NoError(t, err)
		assert.Equal(t, "v1.0.0", project.Version)

		// Act
		assert.NoError(t, driver.DeleteVersion("project-1", "v1.0.0"))
		project, err = driver.FindLatestUploadedVersion("project-1")

		// Assert
		assert.Nil(t, project)
		assert.ErrorIs(t, err, domainerror.ErrProjectNotFound)
	})

	t.Run("Testing overwriting a version with Store makes it the latest uploaded version", func(t *testing.T) {
		// Arrange
		driver := newMemDriver(t)
		assert.NoError(t, driver.Store("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))
		assert.NoError(t, driver.Store("project-1", "v2.0.0", &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))

		// Act
		time.Sleep(time.Second)
		assert.NoError(t, driver.Store("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))
		project, err := driver.FindLatestUploadedVersion("project-1")

		// Assert
		assert.NoError(t, err)
		assert.Equal(t, "v1.0.0", project.Version)
	})
}

func TestFindAll(t *testing.T) {
	// Arrange
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "read-all")
	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc     string
		driver   *DatabaseDriver
		expected []*entity.Project
		err      string
	}{
		{
			desc:   "Testing reading all projects and versions from the database sorted by name and version",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: []*entity.Project{
				{Name: "project-1", Reference: "test/projects/project-1", Format: "plain", Storage: "local", Version: "latest"},
				{Name: "project-1", Reference: "test/projects/project-1", Format: "plain", Storage: "local", Version: "v1.0.0"},
				{Name: "project-2", Reference: "test/projects/project-2", Format: "plain", Storage: "local", Version: "latest"},
				{Name: "project-2", Reference: "test/projects/project-2", Format: "plain", Storage: "local", Version: "v1.0.0"},
			},
		},
		{
			desc:     "Testing error reading all projects when filesystem is not initialized",
			driver:   NewDatabaseDriver(nil, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      ErrFilesystemNotInitialized,
		},
		{
			desc:     "Testing error reading all projects when database path is not initialized",
			driver:   NewDatabaseDriver(fs, "", logger.NewFakeLogger()),
			expected: nil,
			err:      ErrRepositoryPathNotInitialized,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Act
			result, err := test.driver.FindAll()

			// Assert
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, test.expected, result)
			}
		})
	}
}

// newMemDriver returns a driver backed by a fresh in-memory filesystem
// with the repository directory already created (writeV2 requires it).
func newMemDriver(t *testing.T) *DatabaseDriver {
	t.Helper()
	fs := afero.NewMemMapFs()
	assert.NoError(t, afero.NewBasePathFs(fs, "/").MkdirAll("/repository", os.ModePerm))
	return NewDatabaseDriver(fs, "/repository", logger.NewFakeLogger())
}

func TestStore(t *testing.T) {
	tests := []struct {
		desc     string
		id       string
		version  string
		data     *entity.Project
		assertFn func(*testing.T, *DatabaseDriver, string, string)
		err      string
	}{
		{
			desc:    "Testing storing a valid project version and reading it back",
			id:      "project-1",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1", Reference: "project-1.tar.gz", Format: "targz", Storage: "local"},
			assertFn: func(t *testing.T, driver *DatabaseDriver, id, version string) {
				project, err := driver.FindVersion(id, version)
				assert.NoError(t, err)
				assert.Equal(t, &entity.Project{Name: "project-1", Reference: "project-1.tar.gz", Format: "targz", Storage: "local", Version: "v1.0.0"}, project)
				assert.Equal(t, "v1.0.0", project.Version)
			},
		},
		{
			desc:    "Testing storing with empty version defaults to latest",
			id:      "project-1",
			version: "",
			data:    &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"},
			assertFn: func(t *testing.T, driver *DatabaseDriver, id, version string) {
				project, err := driver.Find(id)
				assert.NoError(t, err)
				assert.Equal(t, "latest", project.Version)
			},
		},
		{
			desc:    "Testing storing a second version keeps the first one",
			id:      "project-1",
			version: "v2.0.0",
			data:    &entity.Project{Name: "project-1", Reference: "p2", Format: "plain", Storage: "local"},
			assertFn: func(t *testing.T, driver *DatabaseDriver, id, version string) {
				// Arrange a first version, then Act is repeated by hand below via Store
				assert.NoError(t, driver.Store(id, "v1.0.0", &entity.Project{Name: "project-1", Reference: "p1", Format: "plain", Storage: "local"}))
				versions, err := driver.FindV2(id)
				assert.NoError(t, err)
				assert.Len(t, versions, 2)
			},
		},
		{
			desc:    "Testing error storing when id is not provided",
			id:      "",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1"},
			err:     ErrProjectIDIsNotProvided,
		},
		{
			desc:    "Testing error storing when data is not provided",
			id:      "project-1",
			version: "v1.0.0",
			data:    nil,
			err:     ErrDataToWriteIsNotProvided,
		},
		{
			desc:    "Testing error storing when explicit version mismatches project version",
			id:      "project-1",
			version: "v2.0.0",
			data:    &entity.Project{Name: "project-1", Version: "v1.0.0"},
			err:     ErrVersionMismatch,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Arrange
			driver := newMemDriver(t)

			// Act
			err := driver.Store(test.id, test.version, test.data)

			// Assert
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
			} else {
				assert.NoError(t, err)
				if test.assertFn != nil {
					test.assertFn(t, driver, test.id, test.version)
				}
			}
		})
	}
}

func TestSafeStore(t *testing.T) {
	tests := []struct {
		desc        string
		id          string
		version     string
		data        *entity.Project
		arrangeFunc func(*testing.T, *DatabaseDriver)
		err         string
	}{
		{
			desc:    "Testing safe storing a new project version",
			id:      "project-1",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"},
		},
		{
			desc:    "Testing error safe storing the same version twice",
			id:      "project-1",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1", Reference: "other", Format: "plain", Storage: "local"},
			arrangeFunc: func(t *testing.T, driver *DatabaseDriver) {
				assert.NoError(t, driver.Store("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))
			},
			err: ErrProjectExists,
		},
		{
			desc:    "Testing safe storing a different version of an existing project succeeds",
			id:      "project-1",
			version: "v2.0.0",
			data:    &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"},
			arrangeFunc: func(t *testing.T, driver *DatabaseDriver) {
				assert.NoError(t, driver.Store("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"}))
			},
		},
		{
			desc:    "Testing error safe storing when data is not provided",
			id:      "project-1",
			version: "v1.0.0",
			data:    nil,
			err:     ErrDataToWriteIsNotProvided,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Arrange
			driver := newMemDriver(t)
			if test.arrangeFunc != nil {
				test.arrangeFunc(t, driver)
			}

			// Act
			err := driver.SafeStore(test.id, test.version, test.data)

			// Assert
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
			} else {
				assert.NoError(t, err)
				project, errFind := driver.FindVersion(test.id, test.version)
				assert.NoError(t, errFind)
				assert.Equal(t, test.version, project.Version)
			}
		})
	}
}

func TestWriteV2(t *testing.T) {
	databasePath := "/repository"

	tests := []struct {
		desc     string
		id       string
		version  string
		data     *entity.Project
		driverFn func(*testing.T) *DatabaseDriver
		assertFn func(*testing.T, *DatabaseDriver, string, string)
		err      string
	}{
		{
			desc:    "Testing writeV2 creates a record set for a new project",
			id:      "project-1",
			version: "latest",
			data:    &entity.Project{Name: "project-1", Reference: "project-1", Format: "plain", Storage: "local"},
			driverFn: func(t *testing.T) *DatabaseDriver {
				return newMemDriver(t)
			},
			assertFn: func(t *testing.T, driver *DatabaseDriver, id, version string) {
				_, err := driver.fs.Stat(filepath.Join(databasePath, id))
				assert.NoError(t, err)
				rs, err := driver.readV2(id)
				assert.NoError(t, err)
				assert.Contains(t, rs.Items, version)
				project, err := driver.FindVersion(id, version)
				assert.NoError(t, err)
				assert.Equal(t, "project-1", project.Name)
			},
		},
		{
			desc:    "Testing writeV2 appends a version to an existing record set preserving previous versions",
			id:      "project-1",
			version: "v2.0.0",
			data:    &entity.Project{Name: "project-1", Reference: "p2", Format: "plain", Storage: "local"},
			driverFn: func(t *testing.T) *DatabaseDriver {
				driver := newMemDriver(t)
				assert.NoError(t, driver.writeV2("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "p1", Format: "plain", Storage: "local"}))
				return driver
			},
			assertFn: func(t *testing.T, driver *DatabaseDriver, id, version string) {
				versions, err := driver.FindV2(id)
				assert.NoError(t, err)
				assert.Len(t, versions, 2)
			},
		},
		{
			desc:    "Testing error writing a record when the database path does not exist",
			id:      "project-1",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1"},
			driverFn: func(t *testing.T) *DatabaseDriver {
				return NewDatabaseDriver(afero.NewMemMapFs(), databasePath, logger.NewFakeLogger())
			},
			err: ErrRepositoryPathMustExist,
		},
		{
			desc:    "Testing error writing a record when id is not provided",
			id:      "",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1"},
			driverFn: func(t *testing.T) *DatabaseDriver {
				return newMemDriver(t)
			},
			err: ErrProjectIDIsNotProvided,
		},
		{
			desc:    "Testing error writing a record when data is not provided",
			id:      "project-1",
			version: "v1.0.0",
			data:    nil,
			driverFn: func(t *testing.T) *DatabaseDriver {
				return newMemDriver(t)
			},
			err: ErrDataToWriteIsNotProvided,
		},
		{
			desc:    "Testing error writing a record when filesystem is not initialized",
			id:      "project-1",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1"},
			driverFn: func(t *testing.T) *DatabaseDriver {
				return NewDatabaseDriver(nil, databasePath, logger.NewFakeLogger())
			},
			err: ErrFilesystemNotInitialized,
		},
		{
			desc:    "Testing error writing a record when database path is not initialized",
			id:      "project-1",
			version: "v1.0.0",
			data:    &entity.Project{Name: "project-1"},
			driverFn: func(t *testing.T) *DatabaseDriver {
				return NewDatabaseDriver(afero.NewMemMapFs(), "", logger.NewFakeLogger())
			},
			err: ErrRepositoryPathNotInitialized,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Arrange
			driver := test.driverFn(t)

			// Act
			err := driver.writeV2(test.id, test.version, test.data)

			// Assert
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
			} else {
				assert.NoError(t, err)
				if test.assertFn != nil {
					test.assertFn(t, driver, test.id, test.version)
				}
			}
		})
	}
}

func TestDelete(t *testing.T) {
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "remove")

	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc        string
		id          string
		driver      *DatabaseDriver
		arrangeFunc func(*DatabaseDriver)
		assertFunc  func(*testing.T, *DatabaseDriver)
		err         error
	}{
		{
			desc:   "Testing removing a record from the database",
			id:     "project-1",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			arrangeFunc: func(d *DatabaseDriver) {
				d.fs.OpenFile(filepath.Join(databasePath, "project-1"), os.O_RDWR|os.O_CREATE|os.O_TRUNC, os.ModePerm)
			},
			assertFunc: func(t *testing.T, driver *DatabaseDriver) {

				ok := false

				_, err := driver.fs.Stat(filepath.Join(databasePath, "project-1"))
				if err != nil && os.IsNotExist(err) {
					ok = true
				}

				assert.True(t, ok, "the record was not removed from the database")
			},
			err: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {

			if test.arrangeFunc != nil {
				test.arrangeFunc(test.driver)
			}

			err := test.driver.Delete(test.id)
			if test.err != nil {
				assert.NotNil(t, err, "expected error but got nil")
				assert.Equal(t, test.err.Error(), err.Error())
			} else {
				assert.Nil(t, err, "unexpected error occurred")
				if test.assertFunc != nil {
					test.assertFunc(t, test.driver)
				}
			}
		})
	}
}

func TestInitialize(t *testing.T) {
	// test the Initialize method of the DatabaseDriver. Use a driven test table approach. use a in-memory filsystem. use afero. Start by testing all the errors and then test case where the initialization is successful. In the successful case, check that the database path is created if it does not exist. each test must have a arrange function to prepare the environment and an assert function to check the results.

	tests := []struct {
		desc        string
		database    *DatabaseDriver
		arrangeFunc func(*testing.T, *DatabaseDriver)
		assertFunc  func(*testing.T, *DatabaseDriver)
		err         error
	}{
		{
			desc: "Testing successful initialization of the local database when the database path does not exist",
			database: NewDatabaseDriver(
				afero.NewMemMapFs(),
				filepath.Join("/database"),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, database *DatabaseDriver) {},
			assertFunc: func(t *testing.T, database *DatabaseDriver) {
				_, err := database.fs.Stat(filepath.Join("/database"))
				assert.NoError(t, err)
			},
		},
		{
			desc: "Testing successful initialization of the local database when the database path already exists",
			database: NewDatabaseDriver(
				afero.NewMemMapFs(),
				filepath.Join("/database"),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, database *DatabaseDriver) {
				database.fs.MkdirAll(filepath.Join("/database"), os.ModePerm)
			},
			assertFunc: func(t *testing.T, database *DatabaseDriver) {
				_, err := database.fs.Stat(filepath.Join("/database"))
				assert.NoError(t, err)
			},
		},
		{
			desc: "Testing error initializing the local database when the filesystem is not initialized",
			database: NewDatabaseDriver(
				nil,
				filepath.Join("/database"),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, database *DatabaseDriver) {},
			assertFunc:  func(t *testing.T, database *DatabaseDriver) {},
			err:         fmt.Errorf("%s", ErrFilesystemNotInitialized),
		},
		{
			desc: "Testing error initializing the local database when the database path is not initialized",
			database: NewDatabaseDriver(
				afero.NewMemMapFs(),
				"",
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, database *DatabaseDriver) {},
			assertFunc:  func(t *testing.T, database *DatabaseDriver) {},
			err:         fmt.Errorf("%s", ErrRepositoryPathNotInitialized),
		},
		{
			desc: "Testing error initializing the local database when the database path is a file",
			database: NewDatabaseDriver(
				afero.NewMemMapFs(),
				filepath.Join("/database"),
				logger.NewFakeLogger(),
			),
			arrangeFunc: func(t *testing.T, database *DatabaseDriver) {
				afero.WriteFile(database.fs, filepath.Join("/database"), []byte("test"), os.ModePerm)
			},
			assertFunc: func(t *testing.T, database *DatabaseDriver) {},
			err:        fmt.Errorf("%s: %w", ErrInitializingRepository, fmt.Errorf("%s", ErrRepositoryPathIsNotADirectory)),
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Parallel()

			if test.arrangeFunc != nil {
				test.arrangeFunc(t, test.database)
			}

			err := test.database.Initialize()
			if test.err != nil {
				assert.NotNil(t, err, "expected error but got nil")
				assert.Equal(t, test.err.Error(), err.Error())
			} else {
				assert.Nil(t, err, "unexpected error occurred")
				if test.assertFunc != nil {
					test.assertFunc(t, test.database)
				}
			}
		})
	}
}

func TestRemove(t *testing.T) {
	// Arranging the database with the records needed for the test

	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "remove")
	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc        string
		id          string
		driver      *DatabaseDriver
		arrangeFunc func(*DatabaseDriver)
		assertFunc  func(*testing.T, *DatabaseDriver)
		err         error
	}{
		{
			desc:        "Testing error removing a record from the database when the id is not provided",
			id:          "",
			driver:      NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			arrangeFunc: nil,
			assertFunc:  nil,
			err:         fmt.Errorf("%s", ErrProjectIDIsNotProvided),
		},
		{
			desc:        "Testing error removing a record from the database when the filesystem is not initialized",
			id:          "project-1",
			driver:      NewDatabaseDriver(nil, databasePath, logger.NewFakeLogger()),
			arrangeFunc: nil,
			assertFunc:  nil,
			err:         fmt.Errorf("%s", ErrFilesystemNotInitialized),
		},
		{
			desc:        "Testing error removing a record from the database when the database path is not initialized",
			id:          "project-1",
			driver:      NewDatabaseDriver(fs, "", logger.NewFakeLogger()),
			arrangeFunc: nil,
			assertFunc:  nil,
			err:         fmt.Errorf("%s", ErrRepositoryPathNotInitialized),
		},
		{
			desc:        "Testing removing a record from the database when the record is not found",
			id:          "notfound",
			driver:      NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			arrangeFunc: nil,
			assertFunc:  nil,
			err:         nil,
		},
		{
			// This test case is coupled to the afero NewCopyOnWriteFs file system. That does not allow to remove a file when the file is created on the base file system.
			desc:        "Testing error removing a record from the database",
			id:          "abc",
			driver:      NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			arrangeFunc: func(d *DatabaseDriver) {},
			assertFunc:  func(t *testing.T, driver *DatabaseDriver) {},
			err:         fmt.Errorf("%s: %s", ErrRemovingRecord, "remove fixtures/persistence-project-repository-database-local/remove/abc: file does not exist"),
		},
		{
			desc:   "Testing removing a record from the database",
			id:     "project-1",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			arrangeFunc: func(d *DatabaseDriver) {
				d.fs.OpenFile(filepath.Join(databasePath, "project-1"), os.O_RDWR|os.O_CREATE|os.O_TRUNC, os.ModePerm)
			},
			assertFunc: func(t *testing.T, driver *DatabaseDriver) {

				ok := false

				_, err := driver.fs.Stat(filepath.Join(databasePath, "project-1"))
				if err != nil && os.IsNotExist(err) {
					ok = true
				}

				assert.True(t, ok, "the record was not removed from the database")
			},
			err: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			if test.arrangeFunc != nil {
				test.arrangeFunc(test.driver)
			}

			err := test.driver.remove(test.id)
			if err != nil && test.err != nil {
				assert.Equal(t, test.err.Error(), err.Error())
			} else {
				assert.Nil(t, err, "occured an unexpected error")
				assert.Nil(t, test.err, "an expected error not occurred")

				if test.assertFunc != nil {
					test.assertFunc(t, test.driver)
				}
			}
		})
	}
}

func TestExists(t *testing.T) {
	// Arranging the database with the records needed for the test

	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "exists")

	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	tests := []struct {
		desc     string
		id       string
		driver   *DatabaseDriver
		expected bool
		err      error
	}{
		{
			desc:     "Testing error checking if a record exists in the database when the id is not provided",
			id:       "",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: false,
			err:      fmt.Errorf("%s", ErrProjectIDIsNotProvided),
		},
		{
			desc:     "Testing error checking if a record exists in the database when the filesystem is not initialized",
			id:       "project-1",
			driver:   NewDatabaseDriver(nil, databasePath, logger.NewFakeLogger()),
			expected: false,
			err:      fmt.Errorf("%s", ErrFilesystemNotInitialized),
		},
		{
			desc:     "Testing error checking if a record exists in the database when the database path is not initialized",
			id:       "project-1",
			driver:   NewDatabaseDriver(fs, "", logger.NewFakeLogger()),
			expected: false,
			err:      fmt.Errorf("%s", ErrRepositoryPathNotInitialized),
		},
		{
			desc:     "Testing checking if a record exists in the database",
			id:       "project-1",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: true,
			err:      nil,
		},
		{
			desc:     "Testing checking if a record does not exist in the database",
			id:       "notfound",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: false,
			err:      nil,
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			exists, err := test.driver.exists(test.id)
			if err != nil && test.err != nil {
				assert.Equal(t, test.err.Error(), err.Error())
			} else {
				assert.Nil(t, err, "occured an unexpected error")
				assert.Nil(t, test.err, "an expected error not occurred")
				assert.Equal(t, test.expected, exists)
			}
		})
	}
}

func TestReadV2(t *testing.T) {

	// Arranging the database with the records needed for the test
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "read")

	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)

	expectedCreatedAtTime, _ := time.Parse(time.RFC3339, "2023-10-01T12:00:00Z")
	expectedUpdatedAtTime, _ := time.Parse(time.RFC3339, "2023-10-02T12:00:00Z")

	tests := []struct {
		desc     string
		id       string
		driver   *DatabaseDriver
		expected *RecordSet
		err      error
	}{
		{
			desc:   "Testing reading a valid record from the database that returns a project",
			id:     "project",
			driver: NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: &RecordSet{
				Hash:      "7e66198993494e02fede30b2d20f2601049c82df7c43ebb5c45dfbe34f56848d",
				CreatedAt: expectedCreatedAtTime,
				UpdatedAt: expectedUpdatedAtTime,
				Items: map[string]*Record{
					"latest": {
						Hash:      "cfdae311c3e5fdecd427afd23791582bb1ee7c4065fa0fb8f0555c1d4ea4e4db",
						CreatedAt: expectedCreatedAtTime,
						UpdatedAt: expectedUpdatedAtTime,
						Data:      json.RawMessage([]byte(`{"format": "plain","name": "project-1","reference": "test/projects/project-1","storage": "local"}`)),
					},
					"v1.0.0": {
						Hash:      "cfdae311c3e5fdecd427afd23791582bb1ee7c4065fa0fb8f0555c1d4ea4e4db",
						CreatedAt: expectedCreatedAtTime,
						UpdatedAt: expectedCreatedAtTime,
						Data:      json.RawMessage([]byte(`{"format": "plain","name": "project-1","reference": "test/projects/project-1","storage": "local"}`)),
					},
				},
			},
			err: nil,
		},
		{
			desc:     "Testing error reading a record from the database that returns an error because record set can not be verified due to an invalid hash",
			id:       "not-verified-recordset",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      fmt.Errorf("error verifying record-set: it is not possible to verify the record-set: expected hash: 7e66198993494e02fede30b2d20f2601049c82df7c43ebb5c45dfbe34f56848d"),
		},
		{
			desc:     "Testing error reading a record from the database that returns an error because projectID is not provided",
			id:       "",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      fmt.Errorf("%s: %s", ErrReadingRecord, ErrProjectIDIsNotProvided),
		},
		{
			desc:     "Testing error reading a record from the database when filesystem is not initialized",
			id:       "project-id",
			driver:   NewDatabaseDriver(nil, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      fmt.Errorf("%s", ErrFilesystemNotInitialized),
		},
		{
			desc:     "Testing error reading a record from the database when database path is not initialized",
			id:       "project-id",
			driver:   NewDatabaseDriver(fs, "", logger.NewFakeLogger()),
			expected: nil,
			err:      fmt.Errorf("%s", ErrRepositoryPathNotInitialized),
		},
		{
			desc:     "Testing error reading a record from the database when the record is not found",
			id:       "notfound",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      fmt.Errorf("error reading record: record not found: stat ../../../../../../test/fixtures/persistence-project-repository-database-local/record-set/read/notfound: no such file or directory"),
		},
		{
			desc:     "Testing error reading a record from the database when the record file is a directory",
			id:       "invalid-project-reference",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			err:      fmt.Errorf("%s: %s", ErrInvalidRecordFormat, ErrInvalidRecordFormatIsDir),
		},
		{
			desc:     "Testing error reading a record from the database when the record file is not a valid JSON",
			id:       "invalid-format",
			driver:   NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger()),
			expected: nil,
			// this test case deponds on the error return json.Unmarshal function
			err: fmt.Errorf("%s: %s", ErrExtractingRecordFromRepository, "unexpected end of JSON input"),
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			t.Log(test.desc)

			recordset, err := test.driver.readV2(test.id)

			if err != nil && test.err != nil {
				assert.Equal(t, test.err.Error(), err.Error())
			} else {
				assert.Nil(t, err, "occured an unexpected error")
				assert.Nil(t, test.err, "an expected error not occurred")
				assert.Equal(t, test.expected, recordset)
			}
		})
	}

}

func TestReadAllV2(t *testing.T) {
	// Arrange
	databasePath := filepath.Join("fixtures", "persistence-project-repository-database-local", "record-set", "read-all")
	fs := afero.NewCopyOnWriteFs(
		afero.NewReadOnlyFs(
			afero.NewBasePathFs(afero.NewOsFs(), "../../../../../../test"),
		),
		afero.NewMemMapFs(),
	)
	driver := NewDatabaseDriver(fs, databasePath, logger.NewFakeLogger())

	// Act
	projectList, err := driver.readAllV2()

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, []*entity.Project{
		{Name: "project-1", Reference: "test/projects/project-1", Format: "plain", Storage: "local", Version: "latest"},
		{Name: "project-1", Reference: "test/projects/project-1", Format: "plain", Storage: "local", Version: "v1.0.0"},
		{Name: "project-2", Reference: "test/projects/project-2", Format: "plain", Storage: "local", Version: "latest"},
		{Name: "project-2", Reference: "test/projects/project-2", Format: "plain", Storage: "local", Version: "v1.0.0"},
	}, projectList)
}

func TestDeleteVersion(t *testing.T) {
	tests := []struct {
		desc           string
		id             string
		version        string
		arrangeFunc    func(*testing.T, *DatabaseDriver)
		assertFunc     func(*testing.T, *DatabaseDriver)
		err            string
		expectNotFound bool
	}{
		{
			desc:    "Testing deleting one version of a project keeps the other versions",
			id:      "project-1",
			version: "v1.0.0",
			arrangeFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Arrange
				assert.NoError(t, driver.Store("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1-v1.0.0.tar.gz", Format: "targz", Storage: "local"}))
				assert.NoError(t, driver.Store("project-1", "v2.0.0", &entity.Project{Name: "project-1", Reference: "project-1-v2.0.0.tar.gz", Format: "targz", Storage: "local"}))
			},
			assertFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Assert
				versions, err := driver.FindV2("project-1")
				assert.NoError(t, err)
				assert.Len(t, versions, 1)
				assert.Equal(t, "v2.0.0", versions[0].Version)

				_, err = driver.FindVersion("project-1", "v1.0.0")
				assert.ErrorIs(t, err, domainerror.ErrProjectNotFound)

				_, err = driver.fs.Stat(filepath.Join("/repository", "project-1"))
				assert.NoError(t, err)
			},
		},
		{
			desc:    "Testing deleting the last version of a project removes the record file",
			id:      "project-1",
			version: "v1.0.0",
			arrangeFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Arrange
				assert.NoError(t, driver.Store("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1-v1.0.0.tar.gz", Format: "targz", Storage: "local"}))
			},
			assertFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Assert
				_, err := driver.fs.Stat(filepath.Join("/repository", "project-1"))
				assert.ErrorIs(t, err, os.ErrNotExist)
			},
		},
		{
			desc:    "Testing error deleting a version that does not exist returns a not-found error and keeps existing versions",
			id:      "project-1",
			version: "v9.9.9",
			arrangeFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Arrange
				assert.NoError(t, driver.Store("project-1", "v1.0.0", &entity.Project{Name: "project-1", Reference: "project-1-v1.0.0.tar.gz", Format: "targz", Storage: "local"}))
			},
			assertFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Assert
				versions, err := driver.FindV2("project-1")
				assert.NoError(t, err)
				assert.Len(t, versions, 1)
			},
			err:            ErrProjectVersionNotFound,
			expectNotFound: true,
		},
		{
			desc:           "Testing error deleting a version of a project that does not exist returns a not-found error",
			id:             "notfound",
			version:        "v1.0.0",
			err:            ErrReadingRecordNotFound,
			expectNotFound: true,
		},
		{
			desc:    "Testing error deleting a project version when version is not provided",
			id:      "project-1",
			version: "",
			arrangeFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Arrange
				assert.NoError(t, driver.Store("project-1", "latest", &entity.Project{Name: "project-1", Reference: "project-1-latest.tar.gz", Format: "targz", Storage: "local"}))
			},
			assertFunc: func(t *testing.T, driver *DatabaseDriver) {
				// Assert: the empty version must not be normalised to "latest"
				versions, err := driver.FindV2("project-1")
				assert.NoError(t, err)
				assert.Len(t, versions, 1)
			},
			err:            ErrVersionIsNotProvided,
			expectNotFound: false,
		},
		{
			desc:           "Testing error deleting a project version when id is not provided",
			id:             "",
			version:        "v1.0.0",
			err:            ErrProjectIDIsNotProvided,
			expectNotFound: false,
		},
	}
	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			// Arrange
			driver := newMemDriver(t)
			if test.arrangeFunc != nil {
				test.arrangeFunc(t, driver)
			}

			// Act
			err := driver.DeleteVersion(test.id, test.version)

			// Assert
			assert.Equal(t, test.expectNotFound, errors.Is(err, domainerror.ErrProjectNotFound))
			if test.err != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), test.err)
			} else {
				assert.NoError(t, err)
			}
			if test.assertFunc != nil {
				test.assertFunc(t, driver)
			}
		})
	}
}
