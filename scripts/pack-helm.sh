#!/bin/bash

set -e

# Configuration
CHART_PATH=""
OUTPUT_DIR="./helm-package"
PACKAGE_NAME="helm-airgap-bundle"
VALUES_FILE=""
NAMESPACE="default"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

usage() {
    echo "Usage: $0 -c <chart-path> [-o <output-dir>] [-n <package-name>] [-f <values-file>] [-ns <namespace>]"
    echo ""
    echo "Options:"
    echo "  -c, --chart        Path to Helm chart (required)"
    echo "  -o, --output       Output directory (default: ./helm-package)"
    echo "  -n, --name         Package name (default: helm-airgap-bundle)"
    echo "  -f, --values       Values file for rendering templates"
    echo "  -ns, --namespace   Kubernetes namespace (default: default)"
    echo "  -h, --help         Show this help message"
    echo ""
    echo "Example:"
    echo "  $0 -c ./my-chart -o ./output -n my-app-bundle -f values.yaml"
    exit 1
}

log() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
    exit 1
}

check_dependencies() {
    log "Checking dependencies..."
    
    command -v helm >/dev/null 2>&1 || error "helm is required but not installed"
    command -v docker >/dev/null 2>&1 || error "docker is required but not installed"
    command -v yq >/dev/null 2>&1 || warn "yq not found - using grep/sed for image extraction (less reliable)"
    
    log "Dependencies check passed"
}

extract_images_with_yq() {
    local rendered_yaml="$1"
    
    # Extract images using yq (more reliable)
    images1=$(yq eval '.. | select(has("image")) | .image' "$rendered_yaml" 2>&1)
    if [ $? -ne 0 ]; then
        error "yq failed to extract images: $images1"
    fi
    images1=$(echo "$images1" | grep -v "null" | sort -u || true)

    images2=$(yq eval '.. | select(has("containers")) | .containers[].image' "$rendered_yaml" 2>&1)
    if [ $? -ne 0 ]; then
        error "yq failed to extract container images: $images2"
    fi
    images2=$(echo "$images2" | grep -v "null" | sort -u || true)

    images3=$(yq eval '.. | select(has("initContainers")) | .initContainers[].image' "$rendered_yaml" 2>&1)
    if [ $? -ne 0 ]; then
        error "yq failed to extract initContainer images: $images3"
    fi
    

    images3=$(echo "$images3" | grep -v "null" | sort -u || true)
    echo "---before---"
    echo -e "$images1\n$images2\n$images3" | grep -v '^$' | sort -u
}

extract_images_with_grep() {
    local rendered_yaml="$1"
    
    # Fallback method using grep/sed
    grep -E '^\s*image:\s*' "$rendered_yaml" | \
        sed -E 's/^\s*image:\s*["\'"'"']?([^"'"'"']+)["\'"'"']?\s*$/\1/' | \
        sort -u || true
}

extract_images() {
    local chart_path="$1"
    local values_args="$2"
    local namespace="$3"
    
    log "Extracting images from Helm chart..."
    
    # Create temporary file for rendered templates
    local rendered_yaml=$(mktemp)
    
    # Render Helm templates
    if ! helm template test-release "$chart_path" $values_args --namespace "$namespace" > "$rendered_yaml" 2>/dev/null; then
        error "Failed to render Helm templates. Check your chart and values file."
    fi
    
    log "Rendered templates saved to $rendered_yaml"

    log "Rendered YAML content:"
    
    # Extract images
    local images=""
    if command -v yq >/dev/null 2>&1; then
        images=$(extract_images_with_yq "$rendered_yaml")
    else
        images=$(extract_images_with_grep "$rendered_yaml")
    fi
    
    echo $images | sed 's/^/  /' # Indent for better readability

    # Clean up
    rm -f "$rendered_yaml"
    
    if [ -z "$images" ]; then
        warn "No images found in the chart"
        return
    fi
    
    # Remove duplicates and empty lines
    echo "$images" | grep -v '^$' | sort -u
}

pull_and_save_images() {
    local images="$1"
    local output_dir="$2"
    
    if [ -z "$images" ]; then
        warn "No images to pull"
        return
    fi
    
    log "Pulling and saving Docker images..."
    
    mkdir -p "$output_dir/images"
    
    local image_list_file="$output_dir/image-list.txt"
    echo "$images" > "$image_list_file"
    
    local saved_images=()
    
    while IFS= read -r image; do
        if [ -n "$image" ]; then
            log "Pulling image: $image"
            
            if docker pull "$image"; then
                # Create safe filename
                local safe_name=$(echo "$image" | sed 's/[\/:]/_/g')
                local image_tar="$output_dir/images/${safe_name}.tar"
                
                log "Saving image to $image_tar"
                docker save "$image" -o "$image_tar"
                
                saved_images+=("$image_tar")
            else
                warn "Failed to pull image: $image"
            fi
        fi
    done <<< "$images"
    
    log "Saved ${#saved_images[@]} images"
}

package_chart() {
    local chart_path="$1"
    local output_dir="$2"
    
    log "Packaging Helm chart..."
    
    mkdir -p "$output_dir/chart"
    
    # Package the chart
    helm package "$chart_path" -d "$output_dir/chart"
    
    log "Chart packaged successfully"
}

create_installation_script() {
    local output_dir="$1"
    local package_name="$2"
    local namespace="$3"
    
    log "Creating installation script..."
    
    cat > "$output_dir/install.sh" << 'EOF'
#!/bin/bash

set -e

NAMESPACE="default"
RELEASE_NAME=""
VALUES_FILE=""

usage() {
    echo "Usage: $0 -r <release-name> [-n <namespace>] [-f <values-file>]"
    echo ""
    echo "Options:"
    echo "  -r, --release      Release name (required)"
    echo "  -n, --namespace    Kubernetes namespace (default: default)"
    echo "  -f, --values       Values file for installation"
    echo "  -h, --help         Show this help message"
    exit 1
}

while [[ $# -gt 0 ]]; do
    case $1 in
        -r|--release)
            RELEASE_NAME="$2"
            shift 2
            ;;
        -n|--namespace)
            NAMESPACE="$2"
            shift 2
            ;;
        -f|--values)
            VALUES_FILE="$2"
            shift 2
            ;;
        -h|--help)
            usage
            ;;
        *)
            echo "Unknown option $1"
            usage
            ;;
    esac
done

if [ -z "$RELEASE_NAME" ]; then
    echo "Error: Release name is required"
    usage
fi

echo "Loading Docker images..."
for image_tar in images/*.tar; do
    if [ -f "$image_tar" ]; then
        echo "Loading $image_tar"
        docker load -i "$image_tar"
    fi
done

echo "Installing Helm chart..."
CHART_FILE=$(ls chart/*.tgz | head -n1)

VALUES_ARGS=""
if [ -n "$VALUES_FILE" ]; then
    VALUES_ARGS="-f $VALUES_FILE"
fi

helm install "$RELEASE_NAME" "$CHART_FILE" --namespace "$NAMESPACE" --create-namespace $VALUES_ARGS

echo "Installation completed successfully!"
EOF
    
    chmod +x "$output_dir/install.sh"
    
    # Update namespace in the script
    sed -i "s/NAMESPACE=\"default\"/NAMESPACE=\"$namespace\"/" "$output_dir/install.sh"
}

create_readme() {
    local output_dir="$1"
    local package_name="$2"
    
    cat > "$output_dir/README.md" << EOF
# $package_name - Airgap Installation Bundle

This bundle contains a Helm chart and all its required Docker images for airgap installation.

## Contents

- \`chart/\` - Packaged Helm chart (.tgz file)
- \`images/\` - Docker images (.tar files)
- \`image-list.txt\` - List of all images
- \`install.sh\` - Installation script
- \`README.md\` - This file

## Installation

### Prerequisites

- Docker
- Helm 3.x
- kubectl configured for your cluster

### Steps

1. Transfer this entire directory to your airgap environment
2. Run the installation script:

\`\`\`bash
./install.sh -r <release-name> [-n <namespace>] [-f <values-file>]
\`\`\`

### Examples

\`\`\`bash
# Basic installation
./install.sh -r my-app

# Install in specific namespace with custom values
./install.sh -r my-app -n production -f custom-values.yaml
\`\`\`

### Manual Installation

If you prefer manual installation:

1. Load Docker images:
\`\`\`bash
for img in images/*.tar; do docker load -i "\$img"; done
\`\`\`

2. Install Helm chart:
\`\`\`bash
helm install <release-name> chart/*.tgz --namespace <namespace> --create-namespace
\`\`\`

## Troubleshooting

- Ensure all images are loaded before installing the chart
- Check that your Kubernetes cluster can pull from the local Docker daemon or private registry
- Verify namespace permissions if installation fails

Generated on: $(date)
EOF
}

create_bundle() {
    local output_dir="$1"
    local package_name="$2"
    
    log "Creating final bundle..."
    
    cd "$(dirname "$output_dir")"
    tar -czf "${package_name}.tar.gz" "$(basename "$output_dir")"
    
    log "Bundle created: ${package_name}.tar.gz"
    log "Bundle size: $(du -h "${package_name}.tar.gz" | cut -f1)"
}

main() {
    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -c|--chart)
                CHART_PATH="$2"
                shift 2
                ;;
            -o|--output)
                OUTPUT_DIR="$2"
                shift 2
                ;;
            -n|--name)
                PACKAGE_NAME="$2"
                shift 2
                ;;
            -f|--values)
                VALUES_FILE="$2"
                shift 2
                ;;
            -ns|--namespace)
                NAMESPACE="$2"
                shift 2
                ;;
            -h|--help)
                usage
                ;;
            *)
                echo "Unknown option $1"
                usage
                ;;
        esac
    done
    
    # Validate required arguments
    if [ -z "$CHART_PATH" ]; then
        error "Chart path is required. Use -c or --chart to specify."
    fi
    
    if [ ! -d "$CHART_PATH" ]; then
        error "Chart path does not exist: $CHART_PATH"
    fi
    
    # Check dependencies
    check_dependencies
    
    # Prepare output directory
    rm -rf "$OUTPUT_DIR"
    mkdir -p "$OUTPUT_DIR"
    
    log "Starting Helm chart packaging process..."
    log "Chart: $CHART_PATH"
    log "Output: $OUTPUT_DIR"
    log "Package: $PACKAGE_NAME"
    
    # Build values arguments
    VALUES_ARGS=""
    if [ -n "$VALUES_FILE" ]; then
        if [ ! -f "$VALUES_FILE" ]; then
            error "Values file does not exist: $VALUES_FILE"
        fi
        VALUES_ARGS="--values $VALUES_FILE"
        log "Using values file: $VALUES_FILE"
    fi
    
    # Extract images from chart
    images=$(extract_images "$CHART_PATH" "$VALUES_ARGS" "$NAMESPACE")
    
    if [ -n "$images" ]; then
        log "Found images:"
        echo "$images" | sed 's/^/  /'
        
        # Pull and save images
        pull_and_save_images "$images" "$OUTPUT_DIR"
    fi
    
    # Package chart
    package_chart "$CHART_PATH" "$OUTPUT_DIR"
    
    # Create installation helpers
    create_installation_script "$OUTPUT_DIR" "$PACKAGE_NAME" "$NAMESPACE"
    create_readme "$OUTPUT_DIR" "$PACKAGE_NAME"
    
    # Create final bundle
    create_bundle "$OUTPUT_DIR" "$PACKAGE_NAME"
    
    log "Packaging completed successfully!"
    log ""
    log "Next steps:"
    log "1. Transfer ${PACKAGE_NAME}.tar.gz to your airgap environment"
    log "2. Extract: tar -xzf ${PACKAGE_NAME}.tar.gz"
    log "3. Install: cd $PACKAGE_NAME && ./install.sh -r <release-name>"
}

# Run main function
main "$@"