package functional

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	nethttp "net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/apenella/ransidble/internal/domain/core/entity"
	"github.com/apenella/ransidble/internal/domain/core/service/executor"
	projectService "github.com/apenella/ransidble/internal/domain/core/service/project"
	taskService "github.com/apenella/ransidble/internal/domain/core/service/task"
	"github.com/apenella/ransidble/internal/domain/core/service/workspace"
	"github.com/apenella/ransidble/internal/handler/http"
	projectHandler "github.com/apenella/ransidble/internal/handler/http/project"
	taskHandler "github.com/apenella/ransidble/internal/handler/http/task"
	"github.com/apenella/ransidble/internal/infrastructure/filesystem"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/apenella/ransidble/internal/infrastructure/persistence/project/fetch"
	"github.com/apenella/ransidble/internal/infrastructure/persistence/project/repository/local"
	taskpersistence "github.com/apenella/ransidble/internal/infrastructure/persistence/task"
	"github.com/apenella/ransidble/internal/infrastructure/tar"
	"github.com/apenella/ransidble/internal/infrastructure/unpack"
	"github.com/labstack/echo/v4"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// SuiteCreateTaskAnsiblePlaybook is the test suite for the HTTP server
type SuiteCreateTaskAnsiblePlaybook struct {
	listenAddress string
	router        *echo.Echo
	server        *http.Server

	suite.Suite
}

// SetupSuite runs once before the suite starts running
func (suite *SuiteCreateTaskAnsiblePlaybook) SetupSuite() {
	suite.listenAddress = "0.0.0.0:8080"
}

// SetupTest runs before each test in the suite
func (suite *SuiteCreateTaskAnsiblePlaybook) SetupTest() {
	suite.router = echo.New()
	suite.server = http.NewServer(suite.listenAddress, suite.router, logger.NewFakeLogger())
}

// TearDownTest runs after all tests in this suite have run
func (suite *SuiteCreateTaskAnsiblePlaybook) TearDownTest() {
	suite.server.Stop()
}

// TestTaskAnsiblePlaybook is a functional test for the TaskAnsiblePlaybook endpoint
func (suite *SuiteCreateTaskAnsiblePlaybook) TestCreateTaskAnsiblePlaybook() {

	if suite.server == nil {
		suite.T().Errorf("%s. HTTP server is not initialized", suite.T().Name())
		suite.T().FailNow()
		return
	}

	if suite.router == nil {
		suite.T().Errorf("%s. HTTP router is not initialized", suite.T().Name())
		suite.T().FailNow()
		return
	}

	if suite.listenAddress == "" {
		suite.T().Errorf("%s. Listen address is not initialized", suite.T().Name())
		suite.T().FailNow()
		return
	}

	go func() {
		err := suite.server.Start(context.Background())
		if err != nil {
			suite.T().Errorf("%s. error starting HTTP server: %s", suite.T().Name(), err)
			suite.T().FailNow()
			return
		}
	}()

	errConn := waitHTTPServer(suite.listenAddress, 1*time.Second, 5)
	if errConn != nil {
		suite.T().Errorf("%s. error waiting for HTTP server: %s", suite.T().Name(), errConn)
		suite.T().FailNow()
		return
	}

	tests := []struct {
		desc               string
		method             string
		url                string
		expectedStatusCode int
		expectedBody       string
		// the function returns the dispatcher as a workaround to start the dispatcher within the test function
		arrangeTest func(*SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error)
		parameters  io.ReadCloser
	}{
		{
			desc:       "Testing a request to create an Ansible Playbook task successfully that returns a StatusAccepted status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/project-1/versions/v1.0.0",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				// ansibleExecutorMock is a mock dependency to avoid executing the playbook on every test
				ansibleExecutor := executor.NewMockAnsiblePlaybookExecutor()

				expectedParameters := &entity.AnsiblePlaybookParameters{
					Playbooks:         []string{"site.yml"},
					Check:             false,
					Diff:              false,
					Requirements:      &entity.AnsiblePlaybookRequirements{},
					ExtraVars:         map[string]interface{}{},
					ExtraVarsFile:     []string{},
					FlushCache:        false,
					ForceHandlers:     false,
					Forks:             0,
					Inventory:         "127.0.0.1,",
					Limit:             "",
					ListHosts:         false,
					ListTags:          false,
					ListTasks:         false,
					SkipTags:          "",
					StartAtTask:       "",
					SyntaxCheck:       false,
					Tags:              "",
					VaultID:           "",
					VaultPasswordFile: "",
					Verbose:           false,
					Version:           false,
					Connection:        "local",
					SCPExtraArgs:      "",
					SFTPExtraArgs:     "",
					SSHCommonArgs:     "",
					SSHExtraArgs:      "",
					Timeout:           0,
					User:              "",
					Become:            false,
					BecomeMethod:      "",
					BecomeUser:        "",
				}

				ansibleExecutor.On("Run", mock.Anything, mock.Anything, expectedParameters).Return(nil)

				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, ansibleExecutor)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}

				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusAccepted,
		},
		{
			desc:   "Testing a request to create an Ansible Playbook task successfully passing all the parameters that returns a StatusAccepted status code",
			method: "POST",
			url:    "http://" + suite.listenAddress + "/tasks/ansible-playbook/project-1/versions/v1.0.0",
			parameters: io.NopCloser(strings.NewReader(`
		{
		  "playbooks": ["playbook1.yml", "playbook2.yml"],
		  "check": true,
		  "diff": true,
		  "requirements": {
		    "roles": {
		      "roles": ["role1", "role2"],
		      "api_key": "your_api_key",
		      "ignore_errors": true,
		      "no_deps": true,
		      "role_file": "roles/requirements.yml",
		      "server": "https://galaxy.ansible.com",
		      "timeout": 60,
		      "token": "your_token",
		      "verbose": true
		    },
		    "collections": {
		      "collections": ["collection1", "collection2"],
		      "api_key": "your_api_key",
		      "force_with_deps": true,
		      "pre": true,
		      "timeout": 70,
		      "token": "your_token",
		      "ignore_errors": true,
		      "requirements_file": "collections/requirements.yml",
		      "server": "https://galaxy.ansible.com",
		      "verbose": true
		    }
		  },
		  "extra_vars": {
		    "var1": "value1",
		    "var2": "value2"
		  },
		  "extra_vars_file": ["extra_vars1.yml", "extra_vars2.yml"],
		  "flush_cache": true,
		  "force_handlers": true,
		  "forks": 10,
		  "inventory": "inventory/hosts",
		  "limit": "all",
		  "list_hosts": true,
		  "list_tags": true,
		  "list_tasks": true,
		  "skip_tags": "tag1,tag2",
		  "start_at_task": "task1",
		  "syntax_check": true,
		  "tags": "tag1,tag2",
		  "vault_id": "vault_id",
		  "vault_password_file": "vault_password_file",
		  "verbose": true,
		  "version": true,
		  "connection": "ssh",
		  "scp_extra_args": "scp_extra_args",
		  "sftp_extra_args": "sftp_extra_args",
		  "ssh_common_args": "ssh_common_args",
		  "ssh_extra_args": "ssh_extra_args",
		  "timeout": 30,
		  "user": "ansible",
		  "become": true,
		  "become_method": "sudo",
		  "become_user": "root"
		}
		`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				// ansibleExecutorMock is a mock dependency to avoid executing the playbook on every test
				ansibleExecutor := executor.NewMockAnsiblePlaybookExecutor()

				expectedParameters := &entity.AnsiblePlaybookParameters{
					Playbooks: []string{"playbook1.yml", "playbook2.yml"},
					Check:     true,
					Diff:      true,
					Requirements: &entity.AnsiblePlaybookRequirements{
						Roles: &entity.AnsiblePlaybookRoleRequirements{
							Roles:        []string{"role1", "role2"},
							APIKey:       "your_api_key",
							IgnoreErrors: true,
							NoDeps:       true,
							RoleFile:     "roles/requirements.yml",
							Server:       "https://galaxy.ansible.com",
							Timeout:      60,
							Token:        "your_token",
							Verbose:      true,
						},
						Collections: &entity.AnsiblePlaybookCollectionRequirements{
							Collections:      []string{"collection1", "collection2"},
							APIKey:           "your_api_key",
							ForceWithDeps:    true,
							Pre:              true,
							Timeout:          70,
							Token:            "your_token",
							IgnoreErrors:     true,
							RequirementsFile: "collections/requirements.yml",
							Server:           "https://galaxy.ansible.com",
							Verbose:          true,
						},
					},
					ExtraVars: map[string]interface{}{
						"var1": "value1",
						"var2": "value2",
					},
					ExtraVarsFile:     []string{"extra_vars1.yml", "extra_vars2.yml"},
					FlushCache:        true,
					ForceHandlers:     true,
					Forks:             10,
					Inventory:         "inventory/hosts",
					Limit:             "all",
					ListHosts:         true,
					ListTags:          true,
					ListTasks:         true,
					SkipTags:          "tag1,tag2",
					StartAtTask:       "task1",
					SyntaxCheck:       true,
					Tags:              "tag1,tag2",
					VaultID:           "vault_id",
					VaultPasswordFile: "vault_password_file",
					Verbose:           true,
					Version:           true,
					Connection:        "ssh",
					SCPExtraArgs:      "scp_extra_args",
					SFTPExtraArgs:     "sftp_extra_args",
					SSHCommonArgs:     "ssh_common_args",
					SSHExtraArgs:      "ssh_extra_args",
					Timeout:           30,
					User:              "ansible",
					Become:            true,
					BecomeMethod:      "sudo",
					BecomeUser:        "root",
				}

				ansibleExecutor.On("Run", mock.Anything, mock.Anything, expectedParameters).Return(nil)

				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, ansibleExecutor)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}

				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusAccepted,
		},
		{
			desc:       "Testing a request to create an Ansible Playbook task for a non existing project that returns a StatusNotFound status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/non-existing-project/versions/v1.0.0",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				// ansibleExecutorMock is a mock dependency to avoid executing the playbook on every test
				ansibleExecutor := executor.NewMockAnsiblePlaybookExecutor()

				expectedParameters := &entity.AnsiblePlaybookParameters{
					Playbooks: []string{"site.yml"},

					Requirements:  &entity.AnsiblePlaybookRequirements{},
					ExtraVars:     map[string]interface{}{},
					ExtraVarsFile: []string{},
					Inventory:     "127.0.0.1,",
					Connection:    "local",
				}

				ansibleExecutor.On("Run", mock.Anything, mock.Anything, expectedParameters).Return(nil)

				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, ansibleExecutor)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}

				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusNotFound,
		},
		{
			desc:       "Testing a request to create an Ansible Playbook task with an invalid payload (missing inventory) that returns a StatusBadRequest status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/project-1/versions/v1.0.0",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				// ansibleExecutor is not required for this test. An error is expected before the executor is called
				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, nil)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}

				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusBadRequest,
		},
		{
			desc:       "Testing a request to create an Ansible Playbook task for a non existing version of an existing project that returns a StatusNotFound status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/project-1/versions/v9.9.9",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				ansibleExecutor := executor.NewMockAnsiblePlaybookExecutor()
				ansibleExecutor.On("Run", mock.Anything, mock.Anything, mock.Anything).Return(nil)
				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, ansibleExecutor)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}
				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusNotFound,
		},
		{
			desc:       "Testing a request to the unversioned create task endpoint that returns a StatusAccepted status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/project-1",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				ansibleExecutor := executor.NewMockAnsiblePlaybookExecutor()
				ansibleExecutor.On("Run", mock.Anything, mock.Anything, mock.Anything).Return(nil)
				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, ansibleExecutor)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}
				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusAccepted,
		},
		{
			desc:       "Testing a request to the unversioned create task endpoint for a non existing project that returns a StatusNotFound status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/non-existing-project",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, nil)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}
				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusNotFound,
		},
		{
			desc:       "Testing a request to the create task endpoint with a missing version segment (trailing slash) that returns a StatusNotFound status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/project-1/versions/",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, nil)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}
				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusNotFound,
			expectedBody:       `{"message":"Not Found"}`,
		},
		{
			desc:       "Testing a request to the create task endpoint with a missing version segment (no trailing slash) that returns a StatusNotFound status code",
			method:     "POST",
			url:        "http://" + suite.listenAddress + "/tasks/ansible-playbook/project-1/versions",
			parameters: io.NopCloser(strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`)),
			arrangeTest: func(suite *SuiteCreateTaskAnsiblePlaybook) (*executor.Dispatch, error) {
				dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, nil)
				if err != nil {
					return nil, fmt.Errorf("error arranging router: %s", err)
				}
				return dispatcher, nil
			},
			expectedStatusCode: nethttp.StatusNotFound,
			expectedBody:       `{"message":"Not Found"}`,
		},
	}

	for _, test := range tests {

		if test.arrangeTest != nil {
			dispatcher, err := test.arrangeTest(suite)
			assert.NoError(suite.T(), err)

			go func() {

				defer func() {
					if r := recover(); r != nil {
						suite.T().Errorf("Recovered from panic: %v", r)
					}
				}()
				err := dispatcher.Start(context.TODO())

				assert.NoError(suite.T(), err)
			}()
		}

		input := &InputFunctionalTest{
			desc:       test.desc,
			method:     test.method,
			url:        test.url,
			parameters: test.parameters,
			headers: map[string]string{
				"Content-Type": "application/json",
			},
			expectedStatusCode: test.expectedStatusCode,
			expectedBody:       test.expectedBody,
		}

		err := actAndAssert(suite.T(), input)
		assert.NoError(suite.T(), err)
	}
}

// TestCreateTaskAnsiblePlaybookWithoutVersion ensures the unversioned endpoint resolves the latest uploaded version, pins it on the task, and leaves the project versions listing unchanged.
func (suite *SuiteCreateTaskAnsiblePlaybook) TestCreateTaskAnsiblePlaybookWithoutVersion() {
	// Arrange
	if suite.server == nil || suite.router == nil || suite.listenAddress == "" {
		suite.T().FailNow()
		return
	}

	ansibleExecutor := executor.NewMockAnsiblePlaybookExecutor()
	ansibleExecutor.On("Run", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	dispatcher, err := arrangeTaskAnsiblePlaybookRouter(suite.router, ansibleExecutor)
	assert.NoError(suite.T(), err)

	go func() {
		err := suite.server.Start(context.Background())
		if err != nil {
			suite.T().Errorf("%s. error starting HTTP server: %s", suite.T().Name(), err)
		}
	}()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				suite.T().Errorf("Recovered from panic: %v", r)
			}
		}()
		assert.NoError(suite.T(), dispatcher.Start(context.TODO()))
	}()

	errConn := waitHTTPServer(suite.listenAddress, 1*time.Second, 5)
	if errConn != nil {
		suite.T().Errorf("%s. error waiting for HTTP server: %s", suite.T().Name(), errConn)
		suite.T().FailNow()
		return
	}

	// Act: seeded versions were uploaded out of order (v1.0.0, then 2.0.0, then 1.5.0 latest)
	req, err := nethttp.NewRequest("POST", "http://"+suite.listenAddress+"/tasks/ansible-playbook/project-1", strings.NewReader(`{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}`))
	assert.NoError(suite.T(), err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := nethttp.DefaultClient.Do(req)
	assert.NoError(suite.T(), err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	assert.NoError(suite.T(), err)

	// Assert
	assert.Equal(suite.T(), nethttp.StatusAccepted, resp.StatusCode)
	assert.Equal(suite.T(), 0, len(body))
	location := resp.Header.Get("Location")
	assert.NotEmpty(suite.T(), location)

	// Assert: GET /tasks/{id} shows the concrete pinned project_version
	taskResp, err := nethttp.Get("http://" + suite.listenAddress + location)
	assert.NoError(suite.T(), err)
	defer taskResp.Body.Close()
	var taskBody map[string]interface{}
	assert.NoError(suite.T(), json.NewDecoder(taskResp.Body).Decode(&taskBody))
	assert.Equal(suite.T(), nethttp.StatusOK, taskResp.StatusCode)
	assert.Equal(suite.T(), "1.5.0", taskBody["project_version"])

	// Assert: project versions listing is unchanged, with no implicit latest
	versionsResp, err := nethttp.Get("http://" + suite.listenAddress + "/projects/project-1/versions")
	assert.NoError(suite.T(), err)
	defer versionsResp.Body.Close()
	var versions []string
	assert.NoError(suite.T(), json.NewDecoder(versionsResp.Body).Decode(&versions))
	assert.Equal(suite.T(), nethttp.StatusOK, versionsResp.StatusCode)
	assert.Equal(suite.T(), []string{"1.5.0", "2.0.0", "v1.0.0"}, versions)
	assert.NotContains(suite.T(), versions, "latest")
}

// TestFunctionalSuiteCreateTaskAnsiblePlaybook runs the test suite
func TestFunctionalSuiteCreateTaskAnsiblePlaybook(t *testing.T) {
	suite.Run(t, new(SuiteCreateTaskAnsiblePlaybook))
}

// arrangeTaskAnsiblePlaybookRouter arranges the router for the test. The function returns the dispatcher as a workaround to start the dispatcher within the test function
func arrangeTaskAnsiblePlaybookRouter(router *echo.Echo, ansibleExecutor executor.AnsiblePlaybookExecutor) (*executor.Dispatch, error) {
	log := logger.NewFakeLogger()

	roFsBase := afero.NewReadOnlyFs(afero.NewOsFs())
	rwFs := afero.NewCopyOnWriteFs(roFsBase, afero.NewMemMapFs())
	fs := filesystem.NewFilesystem(rwFs)

	projectsRepository := local.NewDatabaseDriver(
		rwFs,
		filepath.Join("..", "fixtures", "functional-create-task ansible-playbook"),
		log,
	)

	fetchFactory := fetch.NewFactory()
	fetchFactory.Register(
		entity.ProjectTypeLocal,
		fetch.NewLocalStorage(
			rwFs,
			filepath.Join("..", "fixtures", "functional-create-task ansible-playbook"),
			log,
		),
	)

	unpackFactory := unpack.NewFactory()
	unpackFactory.Register(entity.ProjectFormatPlain, unpack.NewPlainFormat(
		rwFs,
		log,
	))

	tarExtractor := tar.NewTar(rwFs, log)
	unpackFactory.Register(entity.ProjectFormatTarGz, unpack.NewTarGzipFormat(
		rwFs,
		tarExtractor,
		log,
	))

	workspaceBuilder := workspace.NewBuilder(
		fs,
		fetchFactory,
		unpackFactory,
		projectsRepository,
		log,
	)

	dispatcher := executor.NewDispatch(
		1,
		workspaceBuilder,
		ansibleExecutor,
		log,
	)

	taskRepository := taskpersistence.NewMemoryTaskRepository(log)
	createTaskAnsiblePlaybookService := taskService.NewCreateTaskAnsiblePlaybookService(
		dispatcher,
		taskRepository,
		projectsRepository,
		log,
	)
	createTaskAnsiblePlaybookHandler := taskHandler.NewCreateTaskAnsiblePlaybookHandler(createTaskAnsiblePlaybookService, log)

	router.POST(http.CreateTaskAnsiblePlaybookPath, createTaskAnsiblePlaybookHandler.Handle)
	router.POST(http.CreateTaskAnsiblePlaybookWithoutVersionPath, createTaskAnsiblePlaybookHandler.Handle)
	notFoundHandler := func(c echo.Context) error {
		return c.JSON(nethttp.StatusNotFound, map[string]string{"message": "Not Found"})
	}
	router.POST(http.CreateTaskAnsiblePlaybookEmptyVersionPath, notFoundHandler)
	router.POST(http.CreateTaskAnsiblePlaybookEmptyVersionNoTrailingSlashPath, notFoundHandler)

	getTaskService := taskService.NewGetTaskService(taskRepository, log)
	getTaskHandler := taskHandler.NewGetTaskHandler(getTaskService, log)
	router.GET(http.GetTaskPath, getTaskHandler.Handle)

	getProjectService := projectService.NewGetProjectService(projectsRepository, log)
	getProjectVersionsHandler := projectHandler.NewGetProjectVersionsHandler(getProjectService, log)
	router.GET(http.GetProjectVersionsPath, getProjectVersionsHandler.Handle)

	return dispatcher, nil
}
