# terraform block - global settings
terraform {
    required_providers {
        docker = {
            source = "kreuzwerker/docker"
            version = "~> 3.0"
        }
    }
}

# provider block - target platforms 
provider "docker" {
    host = "unix:///var/run/docker.sock"
}

data "docker_image" "app" {
    name = "cicd-server:latest"
}

resource "docker_container" "app" {
    name ="cicd-app"
    image = data.docker_image.app.id
    restart = "unless-stopped"

    ports {
        external = 9090
        internal = 8080
    }
}

