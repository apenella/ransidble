package serve

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/apenella/ransidble/internal/configuration"
	"github.com/apenella/ransidble/internal/domain/core/entity"
	"github.com/apenella/ransidble/internal/domain/core/service/executor"
	projectService "github.com/apenella/ransidble/internal/domain/core/service/project"
	taskService "github.com/apenella/ransidble/internal/domain/core/service/task"
	"github.com/apenella/ransidble/internal/domain/core/service/workspace"
	server "github.com/apenella/ransidble/internal/handler/http"
	projectHandler "github.com/apenella/ransidble/internal/handler/http/project"
	taskHandler "github.com/apenella/ransidble/internal/handler/http/task"
	ansibleexecutor "github.com/apenella/ransidble/internal/infrastructure/executor"
	"github.com/apenella/ransidble/internal/infrastructure/filesystem"
	"github.com/apenella/ransidble/internal/infrastructure/logger"
	"github.com/apenella/ransidble/internal/infrastructure/persistence/project/fetch"
	"github.com/apenella/ransidble/internal/infrastructure/persistence/project/repository"
	"github.com/apenella/ransidble/internal/infrastructure/persistence/project/repository/local"
	"github.com/apenella/ransidble/internal/infrastructure/persistence/project/store"
	taskpersistence "github.com/apenella/ransidble/internal/infrastructure/persistence/task"
	"github.com/apenella/ransidble/internal/infrastructure/tar"
	"github.com/apenella/ransidble/internal/infrastructure/unpack"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	// ErrStartDispatcher represents an error when starting the dispatcher
	ErrStartDispatcher = fmt.Errorf("error starting dispatcher")
	// ErrLoadProjects represents an error when loading projects
	ErrLoadProjects = fmt.Errorf("error loading projects")
)

// NewCommand returns a new cobra.Command to serve a Ransidble server
func NewCommand(config *configuration.Configuration) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve is a command to start a Ransidble server",
		Long:  "Serve is a command to start a Ransidble server",
		RunE: func(cmd *cobra.Command, args []string) (err error) {

			log := logger.NewLogger()
			afs := afero.NewOsFs()
			fs := filesystem.NewFilesystem(afs)

			projectLocalRepository := local.NewDatabaseDriver(afs, config.Server.Project.ProjectRepositoryConfiguration.LocalRepositoryPath, log)

			err = projectLocalRepository.Initialize()
			if err != nil {
				log.Error(
					err.Error(),
					map[string]interface{}{
						"component": "Serve",
						"package":   "github.com/apenella/ransidble/internal/handler/cli/serve",
					})
				return err
			}

			projectsRepositoryFactory := repository.NewFactory()
			projectsRepositoryFactory.Register(entity.ProjectTypeLocal, projectLocalRepository)

			projectsRepository := projectsRepositoryFactory.Get(config.Server.Project.ProjectRepositoryConfiguration.Type)

			// At this moment, the project repository loads the projects from the local storage. In the future, the plan is to have a database where you need to create a project before running it.
			// projectsRepository := localprojectpersistence.NewProjectRepository(
			// 	// afs,
			// 	// config.Server.Project.LocalStoragePath,
			// 	projectRepositoryBackendDriver,
			// 	log,
			// )

			// err = projectsRepository.Initialize()
			// if err != nil {
			// 	log.Error(
			// 		err.Error(),
			// 		map[string]interface{}{
			// 			"component": "Serve",
			// 			"package":   "github.com/apenella/ransidble/internal/handler/cli/serve",
			// 		})
			// 	return
			// }

			// Commented because it must be handled from an specific use case
			//
			// errLoadProjects := projectsRepository.LoadProjects()
			// if errLoadProjects != nil {
			// 	errMsg := fmt.Sprintf("%s: %s", ErrLoadProjects, errLoadProjects)

			// 	log.Error(
			// 		errMsg,
			// 		map[string]interface{}{
			// 			"component": "Serve",
			// 			"package":   "github.com/apenella/ransidble/internal/handler/cli/serve",
			// 		})

			// 	err = fmt.Errorf("%s", errMsg)
			// 	return
			// }

			// TO DO: do not fetch from the local storage but from the project repository
			fetchFactory := fetch.NewFactory()
			fetchFactory.Register(
				entity.ProjectTypeLocal,
				fetch.NewLocalStorage(
					afs,
					config.Server.Project.ProjectStorageConfiguration.LocalStoragePath,
					log,
				),
			)

			unpackFactory := unpack.NewFactory()
			unpackFactory.Register(entity.ProjectFormatPlain, unpack.NewPlainFormat(
				afs,
				log,
			))

			tarExtractor := tar.NewTar(afs, log)
			unpackFactory.Register(entity.ProjectFormatTarGz, unpack.NewTarGzipFormat(
				afs,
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
				config.Server.WorkerPoolSize,
				workspaceBuilder,
				ansibleexecutor.NewAnsiblePlaybook(log),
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

			getTaskService := taskService.NewGetTaskService(taskRepository, log)
			getTaskHandler := taskHandler.NewGetTaskHandler(getTaskService, log)

			getProjectService := projectService.NewGetProjectService(projectsRepository, log)
			getProjectHandler := projectHandler.NewGetProjectHandler(getProjectService, log)
			getProjectListHandler := projectHandler.NewGetProjectListHandler(getProjectService, log)
			getProjectVersionsHandler := projectHandler.NewGetProjectVersionsHandler(getProjectService, log)
			getProjectVersionHandler := projectHandler.NewGetProjectVersionHandler(getProjectService, log)

			storeFactory := store.NewFactory()
			localStorageStore := store.NewLocalStorage(
				afs,
				config.Server.Project.ProjectStorageConfiguration.LocalStoragePath,
				log,
			)
			err = localStorageStore.Initialize()
			if err != nil {
				log.Error(
					err.Error(),
					map[string]interface{}{
						"component": "Serve",
						"package":   "github.com/apenella/ransidble/internal/handler/cli/serve",
					})
				return err
			}
			storeFactory.Register(entity.ProjectTypeLocal, localStorageStore)
			createProjectService := projectService.NewCreateProjectService(
				projectsRepository,
				storeFactory,
				log,
			)

			createProjectHandler := projectHandler.NewCreateProjectHandler(createProjectService, log)

			deleteProjectService := projectService.NewDeleteProjectService(
				projectsRepository,
				storeFactory,
				log,
			)

			deleteProjectHandler := projectHandler.NewDeleteProjectHandler(deleteProjectService, log)
			deleteProjectVersionHandler := projectHandler.NewDeleteProjectVersionHandler(deleteProjectService, log)

			router := echo.New()
			router.Use(middleware.Logger())
			router.Use(middleware.GzipWithConfig(middleware.GzipConfig{
				Level: 5,
			}))

			router.POST(server.CreateProjectPath, createProjectHandler.Handle)
			router.POST(server.CreateTaskAnsiblePlaybookPath, createTaskAnsiblePlaybookHandler.Handle)
			router.POST(server.CreateTaskAnsiblePlaybookWithoutVersionPath, createTaskAnsiblePlaybookHandler.Handle)
			// Empty version segment: keep answering 404 (Echo would otherwise answer 405 now that the unversioned route exists).
			notFoundHandler := func(c echo.Context) error {
				return c.JSON(http.StatusNotFound, map[string]string{"message": "Not Found"})
			}
			router.POST(server.CreateTaskAnsiblePlaybookEmptyVersionPath, notFoundHandler)
			router.POST(server.CreateTaskAnsiblePlaybookEmptyVersionNoTrailingSlashPath, notFoundHandler)
			router.GET(server.GetTaskPath, getTaskHandler.Handle)
			router.GET(server.GetProjectPath, getProjectHandler.Handle)
			router.GET(server.GetProjectsPath, getProjectListHandler.Handle)
			router.GET(server.GetProjectVersionsPath, getProjectVersionsHandler.Handle)
			router.GET(server.GetProjectVersionPath, getProjectVersionHandler.Handle)
			router.DELETE(server.DeleteProjectPath, deleteProjectHandler.Handle)
			router.DELETE(server.DeleteProjectVersionPath, deleteProjectVersionHandler.Handle)

			go func() {
				errStartDispatcher := dispatcher.Start(cmd.Context())
				if errStartDispatcher != nil {
					errMsg := fmt.Sprintf("%s: %s", ErrStartDispatcher, errStartDispatcher)
					log.Error(
						errMsg,
						map[string]interface{}{
							"component": "Serve",
							"package":   "github.com/apenella/ransidble/internal/handler/cli/serve",
						})

					err = fmt.Errorf("%s", errMsg)
					return
				}
			}()

			// Wait for interrupt signal to gracefully shutdown the server
			quitCh := make(chan os.Signal, 1)
			signal.Notify(quitCh, syscall.SIGINT, syscall.SIGTERM)
			errListenAndServeCh := make(chan error)

			srv := server.NewServer(config.Server.HTTPListenAddress, router, log)

			var wg sync.WaitGroup
			wg.Add(1)

			go func() {
				errListenAndServe := srv.Start(cmd.Context())
				if errListenAndServe != nil {
					errListenAndServeCh <- errListenAndServe
				}
				wg.Done()
			}()

			select {
			case errListenAndServe := <-errListenAndServeCh:
				if errListenAndServe != nil {
					errMsg := fmt.Sprintf("%s: %s", server.ErrServerStarting, errListenAndServe)
					log.Error(
						errMsg,
						map[string]interface{}{
							"component": "Serve",
							"package":   "github.com/apenella/ransidble/internal/handler/cli/serve",
						})
					err = fmt.Errorf("%s", errMsg)
				}
			case <-quitCh:
				log.Info(
					"Received signal to stop the Ransidble server",
					map[string]interface{}{
						"component": "Serve",
						"package":   "github.com/apenella/ransidble/internal/handler/cli/serve",
					})

				srv.Stop()
				dispatcher.Stop()
			}

			wg.Wait()

			cmd.Println("Ransidble server stopped")

			return
		},
	}

	return cmd
}
