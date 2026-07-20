pipeline {
    agent any

    triggers {
        pollSCM('H/2 * * * *')
    }
    environment {
        IMAGE_NAME = 'cicd-server'
        IMAGE_TAG = "${env.BUILD_NUMBER}"
    }

    stages {
        stage('Build') {
            steps {
                sh 'docker build -t ${IMAGE_NAME}:${IMAGE_TAG} -t ${IMAGE_NAME}:latest .'
            }
        }

        stage('Test') {
            steps {
                sh '''
                    docker rm -f smoke-test || true
                    docker run -d --name smoke-test --network jenkins-net ${IMAGE_NAME}:${IMAGE_TAG}

                    for i in $(seq 1 10); do
                        curl -fsS http://smoke-test:8080/api/healthz && break
                        echo "waiting for server... ($i)"
                        sleep 1
                    done

                    curl -fsS http://smoke-test:8080/api/healthz
                  '''
            }

            post {
                always {
                    sh 'docker rm -f smoke-test || true'
                }
            }
        }

        stage ('Deploy') {
            steps {
                sh '''
                    terraform init -input=false
                    terraform apply -auto-approve -input=false
                   '''
            }
        }
    }
}