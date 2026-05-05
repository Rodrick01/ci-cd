terraform {
  required_providers {
    null = {
      source  = "hashicorp/null"
      version = "~> 3.2.0"
    }
  }
}

resource "null_resource" "nginx_emulated" {
  provisioner "local-exec" {
    command = "echo '🚀 Simulando despliegue de Nginx en puerto 8080 vía CI/CD'"
  }
}
