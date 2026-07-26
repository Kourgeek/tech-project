# Jenkins

## Structure

- `Jenkinsfile` — shared pipeline definition
- `jobs/` — Jenkins job configurations

## Usage

Reference the shared library in your pipeline:

```groovy
pipeline {
    agent any
    stages {
        stage('Build') { ... }
        stage('Test') { ... }
    }
}
```
