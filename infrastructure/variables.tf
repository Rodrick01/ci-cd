variable "container_name" {
  description = "Name of the nginx container"
  type        = string
  default     = "isp-nginx-demo"
}

variable "external_port" {
  description = "External port for Nginx"
  type        = number
  default     = 8080
}
