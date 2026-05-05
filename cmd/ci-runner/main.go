package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"gitlab.com/isp/ci-runner/internal/pipeline"
)

func main() {
	// Definición de variables por flag emulando el input estándar de un CI/CD (e.g., branch main vs pr)
	applyFlag := flag.Bool("apply", false, "Si es true, aplicará los cambios si el plan es exitoso (simulando merge a main)")
	infraPath := flag.String("infra", "../../infrastructure", "Directorio con los archivos de Terraform")
	flag.Parse()

	// Implementamos logging Estructurado usando la librería estándar log/slog de Go
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	logger.Info("Iniciando Dagger CI/CD Runner", "apply_mode", *applyFlag, "pid", os.Getpid())

	// Utilización correcta del contexto raíz
	ctx := context.Background()

	// Inicializamos el pipeline usando la inyección de dependencias
	pm, err := pipeline.NewPipelineManager(ctx, logger)
	if err != nil {
		logger.Error("Error crítico al iniciar el Engine de CI/CD", "error", err)
		os.Exit(1)
	}
	defer pm.Close()

	// Ejecución Orquestada de Jenkins/GithubActions simplificada al máximo y escrita en Go:
	err = pm.EjecutarTerraform(ctx, *infraPath, *applyFlag)
	if err != nil {
		logger.Error("Pipeline falló", "error", err)
		os.Exit(1)
	}

	logger.Info("✅ Pipeline ejecutado de manera exitosa")
}
