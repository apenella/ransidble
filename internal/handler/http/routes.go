package http

// Route constants for API endpoints
const (
	// ProjectBasePath is the base path for all project-related endpoints
	ProjectBasePath = "/projects"
	// CreateProjectPath is the endpoint to create a new project version
	CreateProjectPath = "/projects/:id/versions/:version"
	// GetProjectPath is the endpoint to get a project by ID
	GetProjectPath = "/projects/:id"
	// GetProjectsPath is the endpoint to list all projects
	GetProjectsPath = "/projects"
	// DeleteProjectPath is the endpoint to delete a project by ID
	DeleteProjectPath = "/projects/:id"
	// GetProjectVersionsPath is the endpoint to list the versions of a project by ID
	GetProjectVersionsPath = "/projects/:id/versions"
	// GetProjectVersionPath is the endpoint to get a specific version of a project by ID
	GetProjectVersionPath = "/projects/:id/versions/:version"
	// DeleteProjectVersionPath is the endpoint to delete a specific version of a project by ID
	DeleteProjectVersionPath = "/projects/:id/versions/:version"

	// TaskBasePath is the base path for all task-related endpoints
	TaskBasePath = "/tasks"
	// CreateTaskAnsiblePlaybookPath is the endpoint to create a new Ansible playbook task
	CreateTaskAnsiblePlaybookPath = "/tasks/ansible-playbook/:project_id/versions/:version"
	// CreateTaskAnsiblePlaybookWithoutVersionPath is the endpoint to create a new Ansible playbook task on the latest uploaded project version
	CreateTaskAnsiblePlaybookWithoutVersionPath = "/tasks/ansible-playbook/:project_id"
	// CreateTaskAnsiblePlaybookEmptyVersionPath is the (undefined) endpoint with an empty version segment, kept answering 404
	CreateTaskAnsiblePlaybookEmptyVersionPath = "/tasks/ansible-playbook/:project_id/versions/"
	// CreateTaskAnsiblePlaybookEmptyVersionNoTrailingSlashPath is the (undefined) endpoint with an empty version segment and no trailing slash, kept answering 404
	CreateTaskAnsiblePlaybookEmptyVersionNoTrailingSlashPath = "/tasks/ansible-playbook/:project_id/versions"
	// GetTaskPath is the endpoint to get a task by ID
	GetTaskPath = "/tasks/:id"
	// GetTasksPath is the endpoint to list all tasks
	GetTasksPath = "/tasks"

	// GetHealthPath is the endpoint to check the health of the service
	GetHealthPath = "/health"
)
