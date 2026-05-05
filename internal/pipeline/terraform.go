package pipeline

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"dagger.io/dagger"
)

// PipelineManager concentra las operaciones de integración continua aisladas.
// Implementamos robustez SRE y seguimos las mejores prácticas de Go.
type PipelineManager struct {
	client *dagger.Client
	logger *slog.Logger
}

func NewPipelineManager(ctx context.Context, logger *slog.Logger) (*PipelineManager, error) {
	// Dagger Connect inicializa el engine de CI/CD contra el Docker Daemon local.
	client, err := dagger.Connect(ctx, dagger.WithLogOutput(os.Stderr))

	if err != nil {
		return nil, fmt.Errorf("error conectando a Dagger Engine: %w", err)
	}

	return &PipelineManager{
		client: client,
		logger: logger,
	}, nil
}

// Close asegura la liberación de recursos (Fail-Safe)
func (p *PipelineManager) Close() {
	if p.client != nil {
		p.client.Close()
	}
}

// EjecutarTerraform implementa el flow completo simulando un CI pipeline: Init -> Plan -> [Apply]
func (p *PipelineManager) EjecutarTerraform(ctx context.Context, infraPath string, aplicar bool) error {
	p.logger.Info("Iniciando Pipeline de Terraform", "path", infraPath, "apply", aplicar)

	// 1. Cargar el directorio local con la IaC en el workspace de Dagger
	infraDir := p.client.Host().Directory(infraPath)

	// 3. Preparar el contenedor efímero con la imagen oficial de Terraform (Hashicorp)
	tfContainer := p.client.Container().
		From("hashicorp/terraform:latest").
		WithDirectory("/workspace", infraDir).
		WithWorkdir("/workspace")

	// 4. Ejecutar Terraform Init
	p.logger.Info("Ejecutando terraform init...")
	tfContainer = tfContainer.WithExec([]string{"init"})
	output, err := tfContainer.Stdout(ctx)
	if err != nil {
		return fmt.Errorf("fallo al hacer terraform init: %w", err)
	}
	p.logger.Debug("Salida de Init", "stdout", output)

	// 5. Ejecutar Terraform FMT (Linter de sintaxis básico para estándares empresariales)
	p.logger.Info("Ejecutando terraform fmt -check (Enforcing Standard Layout)...")
	tfContainer = tfContainer.WithExec([]string{"fmt", "-check"})
	_, err = tfContainer.Sync(ctx)
	if err != nil {
		return fmt.Errorf("el código terraform no cumple el formato esperado (terraform fmt -check falló): %w", err)
	}

	// 6. Ejecutar Terraform Plan (Emulación del PR Check)
	p.logger.Info("Ejecutando terraform plan...")
	tfContainerPlan := tfContainer.WithExec([]string{"plan", "-out=tfplan"})
	planOutput, err := tfContainerPlan.Stdout(ctx)
	if err != nil {
		return fmt.Errorf("fallo terraform plan: %w", err)
	}
	p.logger.Info("Plan generado exitosamente", "plan_output", planOutput)

	// 7. Si fue un Merge a Main (simulado con aplicar=true), aplicamos el plan
	if aplicar {
		p.logger.Info("Ejecutando terraform apply...")
		tfContainerApply := tfContainerPlan.WithExec([]string{"apply", "tfplan"})
		applyOutput, err := tfContainerApply.Stdout(ctx)
		if err != nil {
			return fmt.Errorf("fallo al aplicar la infraestructura: %w", err)
		}
		p.logger.Info("Despliegue de infraestructura finalizado exitosamente", "apply_output", applyOutput)
	} else {
		p.logger.Info("Skip de apply: Solo se realizó el Job de Plan (Dry Run).")
	}

	return nil
}
