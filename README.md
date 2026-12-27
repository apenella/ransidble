# Ransidble

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![swagger-editor](https://img.shields.io/badge/open--API-in--editor-brightgreen.svg?style=flat&label=open-api-v3)](https://editor.swagger.io/?url=https://raw.githubusercontent.com/apenella/ransidble/main/api/openapi.yaml)

![Ransidble-logo](docs/images/logo_ransidble.png "Ransidble logo")

Ransidble is a utility that enables you to execute [Ansible](https://www.ansible.com/) commands on remote hosts. It functions as a wrapper over Ansible, allowing users to launch playbooks, roles, and tasks remotely. This is achieved by exposing a REST API in front of Ansible, facilitating the execution of Ansible commands on remote hosts.

- [Ransidble](#ransidble)
  - [Why Ransidble?](#why-ransidble)
  - [How About The Name?](#how-about-the-name)
  - [Server Usage Reference](#server-usage-reference)
    - [Configuring The Ransidble Server](#configuring-the-ransidble-server)
    - [Starting The Ransidble Server](#starting-the-ransidble-server)
  - [REST API Reference](#rest-api-reference)
  - [User Reference](#user-reference)
    - [Concepts](#concepts)
    - [Project Definition](#project-definition)
      - [Project Storage Types](#project-storage-types)
      - [Project Format Types](#project-format-types)
        - [Plain](#plain)
        - [Tar Gz](#tar-gz)
    - [Examples of Requests](#examples-of-requests)
      - [Performing a Request to Create a Project](#performing-a-request-to-create-a-project)
      - [Performing a Request to Execute an Ansible Playbook](#performing-a-request-to-execute-an-ansible-playbook)
      - [Performing a Request Accepting Gzip Encoding](#performing-a-request-accepting-gzip-encoding)
      - [Performing a Rquest to Get the Status of an Execution](#performing-a-rquest-to-get-the-status-of-an-execution)
      - [Performing a Request to Get the Project Details](#performing-a-request-to-get-the-project-details)
      - [Performing a Request to List the Projects](#performing-a-request-to-list-the-projects)
      - [Performing a Request to Delete a Project](#performing-a-request-to-delete-a-project)
  - [Development Reference](#development-reference)
    - [Contributing](#contributing)
    - [Code of Conduct](#code-of-conduct)
    - [Roadmap](#roadmap)
  - [Acknowledgments](#acknowledgments)
  - [License](#license)
 
## Why Ransidble?

The idea for Ransidble was sparked by a question raised in the [Go Ansible](https://github.com/apenella/go-ansible) library. At the time, I didn’t act on it. Later, I found myself managing a group of servers that were isolated and accessible only from specific, audited origins. I needed a secure and controlled way to run Ansible playbooks remotely, without granting broad or direct access.

That’s when Ransidble was born.

Ransidble is a lightweight REST API that allows you to execute Ansible playbooks remotely on your behalf. It acts as a controlled gateway between your automation workflows and restricted infrastructure. In short, Ransidble turns Ansible into a secure, remotely accessible automation service.

While powerful open-source solutions like [AWX](https://github.com/ansible/awx) already exist, Ransidble was built with a different goal in mind:

- Keep it lightweight and simple
- Focus on API-first automation
- Provide a minimal, easy-to-deploy solution

This project is also a personal journey, an opportunity to design and implement a REST API from the ground up, solve a real-world problem, and share the solution with the community.

If you need a simple way to trigger Ansible playbooks inside restricted environments, Ransidble might be exactly what you're looking for. If this resonates with your use case, give it a try, open an issue, or contribute, feedback and collaboration are always welcome.

## How About The Name?

Ransidble is a blend of 'Remote' and 'Ansible,' with a nod to the punk rock band [Rancid](https://rancidrancid.com/).

## Server Usage Reference

### Configuring The Ransidble Server

The Ransidble server can be configured using environment variables. The following table lists the available environment variables:

| Environment Variable | Description | Default Value |
|----------------------|-------------|---------------|
| RANSIDBLE_SERVER_HTTP_LISTEN_ADDRESS | The port where the server listens for incoming requests | :8080 |
| RANSIDBLE_SERVER_LOG_LEVEL | The log level for the server | info |
| RANSIDBLE_SERVER_PROJECT_REPOSITORY_LOCAL_PATH | Path for project repository (if type is local) | repository |
| RANSIDBLE_SERVER_PROJECT_REPOSITORY_TYPE | Project repository type (local, memory) | local |
| RANSIDBLE_SERVER_PROJECT_STORAGE_LOCAL_PATH | Path for project storage (if type is local) | storage |
| RANSIDBLE_SERVER_PROJECT_STORAGE_TYPE | Project storage type (local, memory) | local |
| RANSIDBLE_SERVER_WORKER_POOL_SIZE | The number of workers to execute the commands | 1 |

Ransidble can be also configured using a configuration file. In this case, the file must be named `ransidble.yaml` and placed in the same directory as the binary. Environment variables take precedence over the configuration file.
The following is an example of a configuration file:

```yaml
server:
  http_listen_address: ":8080"
  log_level: info
  worker_pool_size: 5
  project:
    storage:
      local_path: storage
      type: local
    repository:
      local_path: storage
      type: local
```

### Starting The Ransidble Server

```bash
RANSIDBLE_SERVER_LOG_LEVEL=info RANSIDBLE_SERVER_WORKER_POOL_SIZE=3 RANSIDBLE_SERVER_PROJECT_LOCAL_STORAGE_PATH=test/projects  go run cmd/main.go serve
{"data":null,"level":"info","msg":"Starting server on :8080","time":"2024-07-21T20:01:04+02:00"}
{"data":null,"level":"info","msg":"Starting worker 4838bac7-3efe-4a9d-837d-3e61924c5f35","time":"2024-07-21T20:01:04+02:00"}
{"data":null,"level":"info","msg":"Starting worker 50498ab1-72b0-4b8f-a197-a83b527ec874","time":"2024-07-21T20:01:04+02:00"}
{"data":null,"level":"info","msg":"Starting worker 7f05137a-7701-4e88-8aee-1b8fe65d2e80","time":"2024-07-21T20:01:04+02:00"}
{"data":null,"level":"info","msg":"Executing task ecfc92dc-6323-40d6-9bf8-71c4d4d98640","time":"2024-07-21T20:01:19+02:00"}
{"time":"2024-07-21T20:01:19.534469135+02:00","id":"","remote_ip":"127.0.0.1","host":"0.0.0.0:8080","method":"POST","uri":"/tasks/ansible-playbook/project-1/versions/v1.0.0","user_agent":"curl/7.81.0","status":202,"error":"","latency":518245,"latency_human":"518.245µs","bytes_in":77,"bytes_out":46}
{"data":null,"level":"info","msg":"Setup project project-1 to /tmp/ransidble846872083/4838bac7-3efe-4a9d-837d-3e61924c5f35/project-1/ecfc92dc-6323-40d6-9bf8-71c4d4d98640","time":"2024-07-21T20:01:19+02:00"}
[DEPRECATION WARNING]: ANSIBLE_COLLECTIONS_PATHS option, does not fit var
naming standard, use the singular form ANSIBLE_COLLECTIONS_PATH instead. This
feature will be removed from ansible-core in version 2.19. Deprecation warnings
 can be disabled by setting deprecation_warnings=False in ansible.cfg.

PLAY [all] *********************************************************************

TASK [wait for 5 seconds] ******************************************************
Pausing for 5 seconds
(ctrl+C then 'C' = continue early, ctrl+C then 'A' = abort)
ok: [127.0.0.1]

TASK [ansibleplaybook-simple] **************************************************
ok: [127.0.0.1] =>
  msg: Your are running 'ansibleplaybook-simple' example

PLAY RECAP *********************************************************************
127.0.0.1                  : ok=2    changed=0    unreachable=0    failed=0    skipped=0    rescued=0    ignored=0
```

## REST API Reference

The Ransidble provides you with a Open API specification that you can use to interact with the server. The Open API specification is available in the [api/openapi.yaml](api/openapi.yaml) file or through the [Swagger Editor](https://editor.swagger.io/?url=https://raw.githubusercontent.com/apenella/ransidble/main/api/openapi.yaml).

## User Reference

### Concepts

- **Project**: A Project is a packaged unit that contains the source code required to run Ansible, such as playbooks, roles, inventories, and related files.
- **Project repository**: A Project Repository is a logical reference to where a Project’s source code is stored. It contains metadata such as the project name, version, and location, but not necessarily the source code itself.
- **Project store**: A Project Store is the physical storage location where the Project source code is kept. This can be a local filesystem, a remote archive, or another supported storage backend.
- **Fetch**: Fetch is the process of retrieving a Project’s source code from the Project Store and making it available locally so that Ansible commands can be executed.

### Project Definition

To execute an Ansible playbook, you must first define a project. A project serves as the source code for the Ansible playbook.

Each project has the following attributes:

- **Name**: The name of the project. Which is the unique identifier for the project.
- **Reference**: The reference where the project is located in the storage.
- **Storage Type**: The type of storage used to store the project. [This](#project-storage-types) section describes the supported storage types.
- **Format**: The format of the bundle that holds project. [This](#project-format-types) section describes the supported format types.

#### Project Storage Types

The storage type defines where the project is stored. The supported storage types are:

- **local**: The project is stored in the local filesystem. The local storage type stores the project in the local filesystem. You can define the path where projects are stored by using the `RANSIDBLE_SERVER_PROJECT_LOCAL_STORAGE_PATH` environment variable.

#### Project Format Types

The format type defines the structure of the project. The  following sections describe the supported format types.

##### Plain

The plain format is a directory containing the Ansible playbook files.
You can use the `plain` format for a project stored in the local filesystem.

##### Tar Gz

The `targz` format is a tarball compressed with gzip that contains the Ansible playbook files. Ransidble identifies a `targz` project by its `.tar.gz` extension.
You can use the `targz` format for a project stored in the local filesystem.

To prepare a project in the `targz` format, create a tarball compressed with gzip that contains the Ansible playbook files. The following example demonstrates how to create such a tarball from the files stored in the `my-project` directory:

```bash
tar -czvf my-project.tar.gz -C my-project .
```

### Examples of Requests

#### Performing a Request to Create a Project

The following example demonstrates how to create a project using the Ransidble server. Please refer to the [REST API Reference](#rest-api-reference) section for more information.

To create a project, you must have a tarball compressed with gzip that contains the Ansible playbook files. To create the tarball, use the following command:

```bash
tar -czvf my-project.tar.gz -C my-project .
```

Once you have the tarball, you can create the project using the following command:

```bash
curl -i -s -X POST 0.0.0.0:8080/projects/project-1/versions/v1.0.0 -H 'Content-Type: multipart/form-data' -F 'metadata={"format":"targz","storage":"local"};type=application/json' -F 'file=@test/fixtures/projects/project-1.tar.gz'

HTTP/1.1 201 Created
Location: /projects/project-1/versions/v1.0.0
Vary: Accept-Encoding
Date: Tue, 10 Feb 2026 20:11:23 GMT
Content-Length: 0
```

#### Performing a Request to Execute an Ansible Playbook

The following example demonstrates how to execute an Ansible playbook using the Ransidble server. Please refer to the [REST API Reference](#rest-api-reference) section for more information.

```bash
curl -i -s -H "Content-Type: application/json" -X POST 0.0.0.0:8080/tasks/ansible-playbook/project-1/versions/v1.0.0 -d '{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}'

HTTP/1.1 202 Accepted
Location: /tasks/4589842e-d9b3-4914-8856-e813ff3f74bc
Vary: Accept-Encoding
Date: Tue, 03 Mar 2026 07:31:18 GMT
Content-Length: 0
```

Alternatively, omit the version segment to execute the most recently uploaded version of the project. The resolved concrete version is pinned on the task and can be observed as `project_version` via `GET /tasks/{id}`; this is distinct from the version literally labelled `latest` (which you can still request explicitly through the versioned endpoint above):

```bash
curl -i -s -H "Content-Type: application/json" -X POST 0.0.0.0:8080/tasks/ansible-playbook/project-1 -d '{"playbooks": ["site.yml"], "inventory": "127.0.0.1,", "connection": "local"}'

HTTP/1.1 202 Accepted
Location: /tasks/4589842e-d9b3-4914-8856-e813ff3f74bc
Vary: Accept-Encoding
Date: Tue, 03 Mar 2026 07:31:18 GMT
Content-Length: 0
```

#### Performing a Request Accepting Gzip Encoding

```bash
$ curl -H 'Accept-Encoding: gzip' --output /dev/stdout -s -XPOST 0.0.0.0:8080/command/ansible-playbook
r+LIU(ILVHHM.-IMQ(.MNN-.N+'NyI&
```

#### Performing a Rquest to Get the Status of an Execution

```bash
$ curl -s -GET 0.0.0.0:8080/tasks/4589842e-d9b3-4914-8856-e813ff3f74bc | jq
{
  "command": "ansible-playbook",
  "completed_at": "2026-02-10T20:14:31Z",
  "created_at": "2026-02-10T20:14:25Z",
  "executed_at": "2026-02-10T20:14:25Z",
  "id": "4589842e-d9b3-4914-8856-e813ff3f74bc",
  "parameters": {
    "playbooks": [
      "site.yml"
    ],
    "requirements": {},
    "inventory": "127.0.0.1,",
    "connection": "local"
  },
  "project_id": "project-1",
  "project_version": "v1.0.0",
  "status": "SUCCESS"
}
```

#### Performing a Request to Get the Project Details

```bash
$ curl -s 0.0.0.0:8080/projects/project-1 | jq
[
  {
    "format": "targz",
    "name": "project-1",
    "reference": "project-1-v1.0.0.tar.gz",
    "storage": "local",
    "version": "v1.0.0"
  }
]
```

#### Performing a Request to List the Projects

```bash
$ curl -s 0.0.0.0:8080/projects | jq
[
  {
    "format": "targz",
    "name": "project-1",
    "reference": "project-1-v1.0.0.tar.gz",
    "storage": "local",
    "version": "v1.0.0"
  },
  {
    "format": "targz",
    "name": "project-2",
    "reference": "project-2.tar.gz",
    "storage": "local"
  }
]
```

#### Performing a Request to Delete a Project

```bash
curl -i -s -X DELETE 0.0.0.0:8080/projects/project-1

HTTP/1.1 204 No Content
Vary: Accept-Encoding
Date: Mon, 02 Mar 2026 06:55:32 GMT
```

## Development Reference

For design and specification documents, see [`docs/`](docs/):

- [Architecture](docs/architecture.md) — system structure, layer rules,
  lifecycles, and port contracts.
- [Project Management and Versioning](docs/specs/project-management-and-versioning.md)
  — project/versioning API contract.
- [Project Persistence](docs/specs/project-persistence.md) — storage-level
  contract for persisted projects/versions.
- [Task Management and Execution](docs/specs/task-management-and-execution.md)
  — task lifecycle/execution contract.
- [Workspace](docs/specs/workspace.md) — per-task workspace contract.
- [Executor](docs/specs/executor.md) — dispatcher/worker and Ansible
  runner contract.

Project-wide rules (Go standards, lifecycle commands, agent
workflow/verification gates) live in [AGENTS.md](AGENTS.md).

### Contributing

Thank you for your interest in contributing to Ransidble. All contributions are welcome, whether they are bug reports, feature requests, or code contributions!
Please, read the [CONTRIBUTING.md](CONTRIBUTING.md) file for more information.

### Code of Conduct

The Ransidble project is committed to providing a friendly, safe and welcoming environment for all, regardless of gender, sexual orientation, disability, ethnicity, religion, or similar personal characteristic.

We expect all contributors, users, and community members to follow this code of conduct. This includes all interactions within the Ransidble community, whether online, in person, or otherwise.

Please, read the [CODE-OF-CONDUCT.md](CODE-OF-CONDUCT.md) file for more information.

### Roadmap

The roadmap is available in the [ROADMAP.md](ROADMAP.md) file.

## Acknowledgments

## License

Ransidble is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for the full license text.
