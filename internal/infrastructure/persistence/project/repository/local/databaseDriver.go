package local

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	domainerror "github.com/apenella/ransidble/internal/domain/core/error"
	"github.com/apenella/ransidble/internal/domain/ports/repository"
	"github.com/spf13/afero"
)

const (
	// ErrRepositoryPathIsNotADirectory is the error message when the repository path is not a directory.
	ErrRepositoryPathIsNotADirectory = "repository path is not a directory"
	// ErrRepositoryPathMustExist is the error message when the repository path must exist.
	ErrRepositoryPathMustExist = "repository path must exist"
	// ErrRepositoryPathNotInitialized is the error message when the repository path is not initialized.
	ErrRepositoryPathNotInitialized = "repository path not initialized"
	// ErrDataToWriteIsNotProvided is the error message when the data to write is not provided.
	ErrDataToWriteIsNotProvided = "data to write is not provided"
	// ErrExtractingProjectFromRecord is the error message when extracting the project from the record fails.
	ErrExtractingProjectFromRecord = "error extracting project from record"
	// ErrExtractingRecordFromRepository is the error message when extracting the record from the repository fails.
	ErrExtractingRecordFromRepository = "error extracting record from the repository"
	// ErrFilesystemNotInitialized is the error message when the filesystem is not initialized.
	ErrFilesystemNotInitialized = "filesystem not initialized"
	// ErrProjectIDIsNotProvided is the error message when the project ID is required.
	ErrProjectIDIsNotProvided = "project ID is not provided"
	// ErrInitializingRepository is the error message when initializing the repository fails.
	ErrInitializingRepository = "error initializing repository"
	// ErrInvalidRecordFormat is the error message when the record format is invalid.
	ErrInvalidRecordFormat = "invalid record format"
	// ErrInvalidRecordFormatIsDir is the error message when the record format is a directory.
	ErrInvalidRecordFormatIsDir = "record format is a directory"
	// ErrMarshalingDataToGenerateRecord is the error message when marshaling the data to write fails.
	ErrMarshalingDataToGenerateRecord = "error marshaling data to generate the record"
	// ErrMarshalingRecordSetToWrite is the error message when marshaling the record-set to write fails.
	ErrMarshalingRecordSetToWrite = "error marshaling record-set to write"
	// ErrOpeningFileToWriteRecordSet is the error message when opening the file to write the record fails.
	ErrOpeningFileToWriteRecordSet = "error opening file to write record-set"
	// ErrProjectExists is the error message when the project already exists.
	ErrProjectExists = "error project already exists"
	// ErrReadingRecord is the error message when reading the record fails.
	ErrReadingRecord = "error reading record"
	// ErrReadingRecordNotFound is the error message when the record is not found.
	ErrReadingRecordNotFound = "record not found"
	// ErrReadingRecordsFromREpository is the error message when reading the records from the repository fails.
	ErrReadingRecordsFromREpository = "error reading records from repository"
	// ErrReadingRecordSetFromRepository is the error message when reading the record-set from the repository fails.
	ErrReadingRecordSetFromRepository = "error reading record-set from repository"
	// ErrRemovingRecord is the error message when removing the record fails.
	ErrRemovingRecord = "error removing record"
	// ErrStoringProject is the error message when storing the project fails.
	ErrStoringProject = "error storing project"
	// ErrVerifyingRecord is the error message when verifying the record fails.
	ErrVerifyingRecord = "error verifying record"
	// ErrVerifyingRecordInvalidHash is the error message when the record hash is invalid.
	ErrVerifyingRecordInvalidHash = "record hash is invalid"
	// ErrVerifyingRecordSet is the error message when verifying the record-set fails.
	ErrVerifyingRecordSet = "error verifying record-set"
	// ErrVerifyingRecordInvalidHash is the error message when the record hash is invalid.
	ErrVerifyingRecordSetInvalidHash = "record-set hash is invalid"
	// ErrWritingRecordSet is the error message when writing the record-set fails.
	ErrWritingRecordSet = "error writing record-set"
	// ErrStoreingRecordInRecordSet is the error message when storing the record in the record-set fails.
	ErrStoreingRecordInRecordSet = "error storing record in record-set"
	// ErrProjectVersionIsNotProvided is the error message when the project version is required.
	ErrVersionIsNotProvided = "project version is not provided"
	// ErrProjectVersionNotFound is the error message when the requested project version is not found in the record-set.
	ErrProjectVersionNotFound = "project version not found"
	// ErrVersionMismatch is the error message when the explicit version does not match project.Version.
	ErrVersionMismatch = "project version does not match the provided version"
)

// DatabaseDriver is a struct that represents a local database to persist the projects references.
type DatabaseDriver struct {
	// fs path where projects are stored
	fs afero.Fs
	// path is the path to the directory where the projects references are stored
	path string

	logger repository.Logger
}

// Ensure DatabaseDriver implements the ProjectRepository interface
var _ repository.ProjectRepository = (*DatabaseDriver)(nil)

// NewDatabaseDriver creates a new instance of DatabaseDriver.
func NewDatabaseDriver(fs afero.Fs, path string, logger repository.Logger) *DatabaseDriver {
	return &DatabaseDriver{
		fs:     fs,
		logger: logger,
		path:   path,
	}
}

// normalizeVersion returns the authoritative version for a store/find
// operation: the explicit version when provided, otherwise the version
// carried by project, otherwise entity.FallbackVersion.
func normalizeVersion(version string, project *entity.Project) string {
	var normalized string

	normalized = version
	if normalized == "" && project != nil {
		normalized = project.Version
	}
	if normalized == "" {
		normalized = entity.FallbackVersion
	}

	return normalized
}

// projectFromRecord extracts the project stored in record and stamps it
// with version (the record-set key, which is authoritative on read, so
// legacy records stored without a version field still report one).
func (db *DatabaseDriver) projectFromRecord(version string, record *Record) (*entity.Project, error) {
	var project *entity.Project
	var err error

	if record == nil {
		return nil, fmt.Errorf("%s: %s %s", ErrReadingRecord, ErrProjectVersionNotFound, version)
	}

	project, err = record.Project()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ErrExtractingProjectFromRecord, err)
	}

	project.Version = version

	return project, nil
}

// Find a project from the local database. It returns the
// entity.FallbackVersion ("latest") version for backwards compatibility;
// use FindVersion to retrieve a specific version.
func (db *DatabaseDriver) Find(id string) (*entity.Project, error) {
	return db.FindVersion(id, entity.FallbackVersion)
}

// FindV2 return a list with all the versions of a project from the local
// database, sorted by version.
func (db *DatabaseDriver) FindV2(id string) ([]*entity.Project, error) {
	var rs *RecordSet
	var err error
	var versions []string
	var list []*entity.Project
	var project *entity.Project

	rs, err = db.readV2(id)
	if err != nil {
		var recordSetNotFound *RecordSetNotFoundError
		if errors.As(err, &recordSetNotFound) {
			// err already carries the ErrReadingRecord prefix from readV2; wrap once (do not re-add it here).
			return nil, fmt.Errorf("%w: %w", err, domainerror.ErrProjectNotFound)
		}
		return nil, fmt.Errorf("%s: %w", ErrReadingRecord, err)
	}

	for version := range rs.Items {
		versions = append(versions, version)
	}
	sort.Strings(versions)

	list = make([]*entity.Project, 0, len(versions))
	for _, version := range versions {
		project, err = db.projectFromRecord(version, rs.Items[version])
		if err != nil {
			return nil, fmt.Errorf("%s: %s %s: %w", ErrReadingRecord, id, version, err)
		}
		list = append(list, project)
	}

	return list, nil
}

// FindVersion return a project with a specific version from the local
// database. An empty version means entity.FallbackVersion ("latest").
func (db *DatabaseDriver) FindVersion(id, version string) (*entity.Project, error) {
	var rs *RecordSet
	var err error
	var record *Record
	var ok bool

	version = normalizeVersion(version, nil)

	rs, err = db.readV2(id)
	if err != nil {
		var recordSetNotFound *RecordSetNotFoundError
		if errors.As(err, &recordSetNotFound) {
			// err already carries the ErrReadingRecord prefix from readV2; wrap once (do not re-add it here).
			return nil, fmt.Errorf("%w: %w", err, domainerror.ErrProjectNotFound)
		}
		return nil, fmt.Errorf("%s: %w", ErrReadingRecord, err)
	}

	record, ok = rs.Items[version]
	if !ok {
		return nil, fmt.Errorf("%s: %s %s: %s: %w", ErrReadingRecord, ErrProjectVersionNotFound, version, id, domainerror.ErrProjectNotFound)
	}

	return db.projectFromRecord(version, record)
}

// FindLatestUploadedVersion returns the most recently stored version of a
// project from the local database: the version whose record has the
// maximum CreatedAt, tie-broken by the lexicographically greatest version
// label. It is NOT the version literally labelled "latest" (that is
// Find / FindVersion(id, "latest")).
func (db *DatabaseDriver) FindLatestUploadedVersion(id string) (*entity.Project, error) {
	var rs *RecordSet
	var err error
	var bestVersion string
	var bestRecord *Record
	var found bool

	rs, err = db.readV2(id)
	if err != nil {
		var recordSetNotFound *RecordSetNotFoundError
		if errors.As(err, &recordSetNotFound) {
			// err already carries the ErrReadingRecord prefix from readV2; wrap once (do not re-add it here).
			return nil, fmt.Errorf("%w: %w", err, domainerror.ErrProjectNotFound)
		}
		return nil, fmt.Errorf("%s: %w", ErrReadingRecord, err)
	}

	for version, record := range rs.Items {
		if record == nil {
			continue
		}
		if !found || record.CreatedAt.After(bestRecord.CreatedAt) || (record.CreatedAt.Equal(bestRecord.CreatedAt) && version > bestVersion) {
			bestVersion = version
			bestRecord = record
			found = true
		}
	}

	if !found {
		return nil, fmt.Errorf("%s: %s: %s: %w", ErrReadingRecord, ErrProjectVersionNotFound, id, domainerror.ErrProjectNotFound)
	}

	return db.projectFromRecord(bestVersion, bestRecord)
}

// FindAll reads all projects (every version of every project) from the
// local database, sorted by name and version.
func (db *DatabaseDriver) FindAll() ([]*entity.Project, error) {
	return db.readAllV2()
}

// Store stores a project version in the local database, overwriting any
// existing record for that (id, version). The explicit version is
// authoritative; an empty version falls back to project.Version and then
// to entity.FallbackVersion. project.Version is synced to it.
func (db *DatabaseDriver) Store(id, version string, data *entity.Project) error {
	return db.writeV2(id, version, data)
}

// SafeStore stores a project version in the local database only if that
// exact (id, version) does not exist yet; other versions of the same
// project are not affected.
func (db *DatabaseDriver) SafeStore(id, version string, data *entity.Project) error {
	var rs *RecordSet
	var err error

	version = normalizeVersion(version, data)

	if data != nil && data.Version != "" && data.Version != version {
		return fmt.Errorf("%s: %s: %s: %s", ErrStoringProject, ErrVersionMismatch, id, version)
	}

	rs, err = db.readV2(id)
	if err != nil {
		if _, ok := err.(*RecordSetNotFoundError); ok {
			return db.writeV2(id, version, data)
		}
		// readV2 wraps not-found errors from FindVersion-style calls; treat a
		// directly typed error as "no record-set yet" as well.
		var notFound *RecordSetNotFoundError
		if errorsAsRecordSetNotFound(err, &notFound) {
			return db.writeV2(id, version, data)
		}
		return fmt.Errorf("%s: %w", ErrStoringProject, err)
	}

	if _, exists := rs.Items[version]; exists {
		return fmt.Errorf("%s: %s %s: %s", ErrStoringProject, id, version, ErrProjectExists)
	}

	return db.writeV2(id, version, data)
}

// errorsAsRecordSetNotFound reports whether err wraps a *RecordSetNotFoundError.
func errorsAsRecordSetNotFound(err error, target **RecordSetNotFoundError) bool {
	return errors.As(err, target)
}

// Delete deletes a project (the whole record-set, i.e. all of its
// versions) from the local database.
func (db *DatabaseDriver) Delete(id string) error {
	return db.remove(id)
}

// DeleteVersion deletes a single version of a project from the local
// database. When the deleted version was the last one in the record-set,
// the record file is removed; otherwise the remaining record-set is
// written back. An empty version is an error and is never normalised to
// the fallback version.
func (db *DatabaseDriver) DeleteVersion(id, version string) error {
	var rs *RecordSet
	var err error
	var ok bool

	if version == "" {
		db.logger.Error(
			ErrVersionIsNotProvided,
			map[string]interface{}{
				"component":  "DatabaseDriver.DeleteVersion",
				"package":    packageName,
				"project_id": id,
			},
		)
		return fmt.Errorf("%s", ErrVersionIsNotProvided)
	}

	if id == "" {
		db.logger.Error(
			ErrProjectIDIsNotProvided,
			map[string]interface{}{
				"component": "DatabaseDriver.DeleteVersion",
				"package":   packageName,
			},
		)
		return fmt.Errorf("%s", ErrProjectIDIsNotProvided)
	}

	rs, err = db.readV2(id)
	if err != nil {
		var recordSetNotFound *RecordSetNotFoundError
		if errors.As(err, &recordSetNotFound) {
			// err already carries the ErrReadingRecord prefix from readV2; wrap once (do not re-add it here).
			return fmt.Errorf("%w: %w", err, domainerror.ErrProjectNotFound)
		}
		return fmt.Errorf("%s: %w", ErrReadingRecord, err)
	}

	_, ok = rs.Items[version]
	if !ok {
		return fmt.Errorf("%s: %s %s: %s: %w", ErrReadingRecord, ErrProjectVersionNotFound, version, id, domainerror.ErrProjectNotFound)
	}

	err = rs.DeleteRecord(version)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrRemovingRecord, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.DeleteVersion",
				"package":         packageName,
				"project_id":      id,
				"project_version": version,
			},
		)
		return fmt.Errorf("%s: %w", ErrRemovingRecord, err)
	}

	if len(rs.Items) == 0 {
		return db.remove(id)
	}

	return db.writeRecordSet(id, version, rs)
}

// Initialize initializes the local database.
func (db *DatabaseDriver) Initialize() error {
	if db.fs == nil {
		db.logger.Error(
			ErrFilesystemNotInitialized,
			map[string]interface{}{
				"component": "DatabaseDriver.initialize",
				"package":   packageName,
			},
		)
		return fmt.Errorf("%s", ErrFilesystemNotInitialized)
	}

	if db.path == "" {
		db.logger.Error(
			ErrRepositoryPathNotInitialized,
			map[string]interface{}{
				"component": "DatabaseDriver.initialize",
				"package":   packageName,
			},
		)
		return fmt.Errorf("%s", ErrRepositoryPathNotInitialized)
	}

	info, err := db.fs.Stat(db.path)
	if err != nil {
		if os.IsNotExist(err) {
			db.logger.Info(
				"Creating local project repository",
				map[string]interface{}{
					"component": "DatabaseDriver.initialize",
					"package":   packageName,
					"path":      db.path,
				},
			)

			errMkdir := db.fs.MkdirAll(db.path, 0755)
			if errMkdir != nil {
				db.logger.Error(
					fmt.Sprintf("%s: %s", ErrInitializingRepository, errMkdir.Error()),
					map[string]interface{}{
						"component": "DatabaseDriver.initialize",
						"package":   packageName,
						"path":      db.path,
					},
				)
				return fmt.Errorf("%s: %w", ErrInitializingRepository, errMkdir)
			}
			return nil
		}
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrInitializingRepository, err.Error()),
			map[string]interface{}{
				"component": "DatabaseDriver.initialize",
				"package":   packageName,
				"path":      db.path,
			},
		)
		return fmt.Errorf("%s: %w", ErrInitializingRepository, err)
	}

	// ensure the database path is a directory otherwise it cannot be used as a database
	if !info.IsDir() {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrInitializingRepository, ErrRepositoryPathIsNotADirectory),
			map[string]interface{}{
				"component": "DatabaseDriver.initialize",
				"package":   packageName,
				"path":      db.path,
			},
		)
		return fmt.Errorf("%s: %w", ErrInitializingRepository, fmt.Errorf("%s", ErrRepositoryPathIsNotADirectory))
	}

	return nil
}

//
// Private methods to manage the local database
//

// read return a record set from the repository
func (db *DatabaseDriver) readV2(projectID string) (*RecordSet, error) {
	var err error
	var recordSetContent []byte
	var recordSetFile afero.File
	var recordSetFileInfo os.FileInfo
	var recordSet *RecordSet
	// var record *Record
	var verifiedRecordSet bool

	if projectID == "" {
		msg := fmt.Sprintf("%s: %s", ErrReadingRecord, ErrProjectIDIsNotProvided)
		db.logger.Error(
			msg,
			map[string]interface{}{
				"component": "DatabaseDriver.read",
				"package":   packageName,
			},
		)

		return nil, fmt.Errorf("%s", msg)
	}

	if db.fs == nil {
		db.logger.Error(
			ErrFilesystemNotInitialized,
			map[string]interface{}{
				"component":  "DatabaseDriver.read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", ErrFilesystemNotInitialized)
	}

	if db.path == "" {
		db.logger.Error(
			ErrRepositoryPathNotInitialized,
			map[string]interface{}{
				"component":  "DatabaseDriver.read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", ErrRepositoryPathNotInitialized)
	}

	recordSetPath := filepath.Join(db.path, projectID)

	recordSetFileInfo, err = db.fs.Stat(recordSetPath)
	if err != nil {
		if os.IsNotExist(err) {
			msgErr := fmt.Sprintf("%s: %s: %s", ErrReadingRecord, ErrReadingRecordNotFound, err.Error())
			db.logger.Error(
				msgErr,
				map[string]interface{}{
					"component":  "DatabaseDriver.read",
					"package":    packageName,
					"project_id": projectID,
				},
			)

			return nil, NewRecordSetNotFoundError(fmt.Errorf("%s", msgErr))
		}

		msgErr := fmt.Sprintf("%s: %s", ErrReadingRecord, err.Error())
		db.logger.Error(
			msgErr,
			map[string]interface{}{
				"component":  "DatabaseDriver.read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", msgErr)
	}

	if recordSetFileInfo.IsDir() {
		msgErr := fmt.Sprintf("%s: %s", ErrInvalidRecordFormat, ErrInvalidRecordFormatIsDir)
		db.logger.Error(
			msgErr,
			map[string]interface{}{
				"component":  "DatabaseDriver.read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", msgErr)
	}

	recordSetFile, err = db.fs.Open(recordSetPath)
	if err != nil {
		msgErr := fmt.Sprintf("%s: %s", ErrReadingRecord, err.Error())
		db.logger.Error(
			msgErr,
			map[string]interface{}{
				"component":  "DatabaseDriver.read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", msgErr)
	}
	defer recordSetFile.Close()

	recordSetContent, err = io.ReadAll(recordSetFile)
	if err != nil {
		msgErr := fmt.Sprintf("%s: %s", ErrReadingRecord, err.Error())
		db.logger.Error(
			msgErr,
			map[string]interface{}{
				"component":  "DatabaseDriver.read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", msgErr)
	}

	err = json.Unmarshal(recordSetContent, &recordSet)
	if err != nil {
		msgErr := fmt.Sprintf("%s: %s", ErrExtractingRecordFromRepository, err.Error())
		db.logger.Error(
			msgErr,

			map[string]interface{}{
				"component":  "DatabaseDriver.read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", msgErr)
	}

	verifiedRecordSet, err = recordSet.Verify()
	if err != nil {
		msgErr := fmt.Sprintf("%s: %s", ErrVerifyingRecordSet, err.Error())
		db.logger.Error(
			msgErr,
			map[string]interface{}{
				"component":  "DatabaseDriver.Read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", msgErr)
	}

	if !verifiedRecordSet {
		msgErr := fmt.Sprintf("%s: %s", ErrVerifyingRecordSet, ErrVerifyingRecordSetInvalidHash)
		db.logger.Error(
			msgErr,
			map[string]interface{}{
				"component":  "DatabaseDriver.Read",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return nil, fmt.Errorf("%s", msgErr)
	}

	return recordSet, nil
}

// readAllV2 return a list of all the records from the record-set of the repository
func (db *DatabaseDriver) readAllV2() ([]*entity.Project, error) {
	var projectList []*entity.Project
	var err error

	if db.fs == nil {
		db.logger.Error(
			ErrFilesystemNotInitialized,
			map[string]interface{}{
				"component": "DatabaseDriver.ReadAllV2",
				"package":   packageName,
			},
		)

		return nil, fmt.Errorf("%s", ErrFilesystemNotInitialized)
	}
	if db.path == "" {
		db.logger.Error(
			ErrRepositoryPathNotInitialized,
			map[string]interface{}{
				"component": "DatabaseDriver.ReadAllV2",
				"package":   packageName,
			},
		)

		return nil, fmt.Errorf("%s", ErrRepositoryPathNotInitialized)
	}

	err = afero.Walk(db.fs, db.path, func(path string, info os.FileInfo, err error) error {
		var recordSet *RecordSet
		var errIteration error

		if err != nil {
			recordID := ""
			if info != nil {
				recordID = info.Name()
			}
			db.logger.Error(
				fmt.Sprintf("%s: %s", ErrReadingRecordsFromREpository, err.Error()),
				map[string]interface{}{
					"component": "DatabaseDriver.ReadAllV2",
					"package":   packageName,
					"record_id": recordID,
				},
			)
			return fmt.Errorf("%s: %w", ErrReadingRecordsFromREpository, err)
		}

		if info.IsDir() {
			db.logger.Debug(
				fmt.Sprintf("%s: %s", ErrInvalidRecordFormat, ErrInvalidRecordFormatIsDir),
				map[string]interface{}{
					"component": "DatabaseDriver.ReadAllV2",
					"package":   packageName,
					"record_id": info.Name(),
				},
			)

			// Intentionally continue to the next record if there is an error reading the current one, to avoid stopping the whole process due to a single error. The user can check the logs to see which records had issues and take action accordingly.
			return nil
		}

		recordSet, errIteration = db.readV2(info.Name())
		if errIteration != nil {
			db.logger.Error(
				fmt.Sprintf("%s: %s", ErrReadingRecordsFromREpository, errIteration.Error()),
				map[string]interface{}{
					"component": "DatabaseDriver.ReadAllV2",
					"package":   packageName,
					"record_id": info.Name(),
				},
			)

			// Intentionally continue to the next record if there is an error reading the current one, to avoid stopping the whole process due to a single error. The user can check the logs to see which records had issues and take action accordingly.
			return nil
		}

		versions := make([]string, 0, len(recordSet.Items))
		for version := range recordSet.Items {
			versions = append(versions, version)
		}
		sort.Strings(versions)

		for _, version := range versions {
			record := recordSet.Items[version]
			project, errProject := db.projectFromRecord(version, record)
			if errProject != nil {
				db.logger.Error(
					fmt.Sprintf("%s: %s", ErrExtractingProjectFromRecord, errProject.Error()),
					map[string]interface{}{
						"component": "DatabaseDriver.ReadAllV2",
						"package":   packageName,
						"record_id": info.Name(),
					},
				)
				continue
			}

			projectList = append(projectList, project)
		}

		return nil
	})

	if err != nil {
		db.logger.Error(
			ErrReadingRecordsFromREpository,
			map[string]interface{}{
				"component": "DatabaseDriver.ReadAllV2",
				"package":   packageName,
				"record_id": err.Error(),
			},
		)
		return nil, fmt.Errorf("%s: %w", ErrReadingRecordsFromREpository, err)
	}

	sort.Slice(projectList, func(i, j int) bool {
		if projectList[i].Name != projectList[j].Name {
			return projectList[i].Name < projectList[j].Name
		}
		return projectList[i].Version < projectList[j].Version
	})

	return projectList, nil
}

// Write a project to the local database.
func (db *DatabaseDriver) writeV2(projectID, projectVersion string, project *entity.Project) error {

	var err error
	var record *Record
	var recordSet *RecordSet

	if projectID == "" {
		db.logger.Error(
			ErrProjectIDIsNotProvided,
			map[string]interface{}{
				"component": "DatabaseDriver.Write",
				"package":   packageName,
			},
		)

		return fmt.Errorf("%s", ErrProjectIDIsNotProvided)
	}

	projectVersion = normalizeVersion(projectVersion, project)
	if project != nil && project.Version != "" && project.Version != projectVersion {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrVersionMismatch, project.Version),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_id":      projectID,
				"project_version": projectVersion,
			},
		)

		return fmt.Errorf("%s: %s: %s", ErrVersionMismatch, projectID, projectVersion)
	}
	if project != nil {
		project.Version = projectVersion
	}

	if project == nil {
		db.logger.Error(
			ErrDataToWriteIsNotProvided,
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_id":      projectID,
				"project_version": projectVersion,
			},
		)
		return fmt.Errorf("%s", ErrDataToWriteIsNotProvided)
	}

	if db.fs == nil {
		db.logger.Error(
			ErrFilesystemNotInitialized,
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_id":      projectID,
				"project_version": projectVersion,
			},
		)
		return fmt.Errorf("%s", ErrFilesystemNotInitialized)
	}

	if db.path == "" {
		db.logger.Error(
			ErrRepositoryPathNotInitialized,
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_data":    project,
				"project_id":      projectID,
				"project_version": projectVersion,
			},
		)
		return fmt.Errorf("%s", ErrRepositoryPathNotInitialized)
	}

	_, err = db.fs.Stat(db.path)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrRepositoryPathMustExist, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"path":            db.path,
				"project_version": projectVersion,
				"record_id":       projectID,
			},
		)
		return fmt.Errorf("%s: %w", ErrRepositoryPathMustExist, err)
	}

	recordSet, err = db.readV2(projectID)
	if err != nil {
		if _, ok := err.(*RecordSetNotFoundError); ok {
			recordSet = NewRecordSet()
		} else {
			msgErr := fmt.Sprintf("%s: %s", ErrReadingRecordSetFromRepository, err.Error())
			db.logger.Error(
				msgErr,
				map[string]interface{}{
					"component":       "DatabaseDriver.Write",
					"package":         packageName,
					"project_id":      projectID,
					"project_version": projectVersion,
				},
			)
			return fmt.Errorf("%s", msgErr)
		}
	}

	projectDataBytes, err := json.Marshal(project)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrMarshalingDataToGenerateRecord, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_data":    project,
				"project_version": projectVersion,
				"project_id":      projectID,
			},
		)
		return fmt.Errorf("%s: %w", ErrMarshalingDataToGenerateRecord, err)
	}

	record, err = CreateRecord(projectDataBytes)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrCreatingRecord, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_version": projectVersion,
				"project_id":      projectID,
			},
		)
		return fmt.Errorf("%s: %w", ErrCreatingRecord, err)
	}

	err = recordSet.StoreRecord(projectVersion, record)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrStoreingRecordInRecordSet, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_data":    project,
				"project_version": projectVersion,
				"project_id":      projectID,
			},
		)
		return fmt.Errorf("%s: %w", ErrStoreingRecordInRecordSet, err)
	}

	return db.writeRecordSet(projectID, projectVersion, recordSet)
}

// writeRecordSet marshals a record-set and writes it to the local database file for the given project.
func (db *DatabaseDriver) writeRecordSet(projectID, projectVersion string, recordSet *RecordSet) error {
	var err error
	var recordSetFile afero.File
	var recordSetContent []byte

	if db.fs == nil {
		db.logger.Error(
			ErrFilesystemNotInitialized,
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_id":      projectID,
				"project_version": projectVersion,
			},
		)
		return fmt.Errorf("%s", ErrFilesystemNotInitialized)
	}

	if db.path == "" {
		db.logger.Error(
			ErrRepositoryPathNotInitialized,
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_id":      projectID,
				"project_version": projectVersion,
			},
		)
		return fmt.Errorf("%s", ErrRepositoryPathNotInitialized)
	}

	recordSetContent, err = json.Marshal(recordSet)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrMarshalingRecordSetToWrite, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_version": projectVersion,
				"project_id":      projectID,
			},
		)
		return fmt.Errorf("%s: %w", ErrMarshalingRecordSetToWrite, err)
	}

	recordSetFile, err = db.fs.OpenFile(
		filepath.Join(db.path, projectID),
		os.O_RDWR|os.O_CREATE|os.O_TRUNC,
		0644,
	)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrOpeningFileToWriteRecordSet, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"project_version": projectVersion,
				"project_id":      projectID,
			},
		)
		return fmt.Errorf("%s: %w", ErrOpeningFileToWriteRecordSet, err)
	}
	defer recordSetFile.Close()

	_, err = recordSetFile.Write(recordSetContent)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrWritingRecordSet, err.Error()),
			map[string]interface{}{
				"component":       "DatabaseDriver.Write",
				"package":         packageName,
				"record_set_data": recordSet,
				"project_version": projectVersion,
				"project_id":      projectID,
			},
		)
		return fmt.Errorf("%s: %w", ErrWritingRecordSet, err)
	}

	return nil
}

// Remove a project from the local database.
func (db *DatabaseDriver) remove(projectID string) error {
	var reference string
	var err error
	var exists bool

	if projectID == "" {
		db.logger.Error(
			ErrProjectIDIsNotProvided,
			map[string]interface{}{
				"component":  "DatabaseDriver.Remove",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return fmt.Errorf("%s", ErrProjectIDIsNotProvided)
	}

	if db.fs == nil {
		db.logger.Error(
			ErrFilesystemNotInitialized,
			map[string]interface{}{
				"component":  "DatabaseDriver.Remove",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return fmt.Errorf("%s", ErrFilesystemNotInitialized)
	}

	if db.path == "" {
		db.logger.Error(
			ErrRepositoryPathNotInitialized,
			map[string]interface{}{
				"component":  "DatabaseDriver.Remove",
				"package":    packageName,
				"project_id": projectID,
			},
		)
		return fmt.Errorf("%s", ErrRepositoryPathNotInitialized)

	}

	exists, err = db.exists(projectID)
	if !exists {
		db.logger.Debug(
			"Record could not be removed: not found",
			map[string]interface{}{
				"component":  "DatabaseDriver.Remove",
				"package":    packageName,
				"project_id": projectID,
			},
		)
		return nil
	}
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrRemovingRecord, err.Error()),
			map[string]interface{}{
				"component":  "DatabaseDriver.Remove",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return fmt.Errorf("%s: %w", ErrRemovingRecord, err)
	}

	reference = filepath.Join(db.path, projectID)
	err = db.fs.Remove(reference)
	if err != nil {
		db.logger.Error(
			fmt.Sprintf("%s: %s", ErrRemovingRecord, err.Error()),
			map[string]interface{}{
				"component":  "DatabaseDriver.Remove",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return fmt.Errorf("%s: %w", ErrRemovingRecord, err)
	}

	db.logger.Debug(
		"Record removed",
		map[string]interface{}{
			"component":  "DatabaseDriver.Remove",
			"package":    packageName,
			"project_id": projectID,
		},
	)

	return nil
}

// Exists checks if a project exists in the local database.
func (db *DatabaseDriver) exists(projectID string) (bool, error) {
	var reference string
	var err error

	if projectID == "" {
		db.logger.Error(
			ErrProjectIDIsNotProvided,
			map[string]interface{}{
				"component":  "DatabaseDriver.Exists",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return false, fmt.Errorf("%s", ErrProjectIDIsNotProvided)
	}

	if db.fs == nil {
		db.logger.Error(
			ErrFilesystemNotInitialized,
			map[string]interface{}{
				"component":  "DatabaseDriver.Exists",
				"package":    packageName,
				"project_id": projectID,
			},
		)
		return false, fmt.Errorf("%s", ErrFilesystemNotInitialized)
	}

	if db.path == "" {
		db.logger.Error(
			ErrRepositoryPathNotInitialized,
			map[string]interface{}{
				"component":  "DatabaseDriver.Exists",
				"package":    packageName,
				"project_id": projectID,
			},
		)
		return false, fmt.Errorf("%s", ErrRepositoryPathNotInitialized)
	}

	reference = filepath.Join(db.path, projectID)
	_, err = db.fs.Stat(reference)
	if err != nil {
		if os.IsNotExist(err) {
			db.logger.Debug(
				ErrReadingRecordNotFound,
				map[string]interface{}{
					"component":  "DatabaseDriver.Exists",
					"package":    packageName,
					"project_id": projectID,
				},
			)

			return false, nil
		}

		db.logger.Error(
			ErrReadingRecord,
			map[string]interface{}{
				"component":  "DatabaseDriver.Exists",
				"package":    packageName,
				"project_id": projectID,
			},
		)

		return false, fmt.Errorf("%s: %w", ErrReadingRecord, err)
	}

	return true, nil
}
