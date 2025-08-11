#!/usr/bin/env python3

import os
import json
import subprocess
import sys
from pathlib import Path
from collections import defaultdict

class DockerLayerAnalyzer:
    def __init__(self):
        self.overlay_dir = Path("/var/lib/docker/overlay2")
        self.docker_dir = Path("/var/lib/docker")
        self.layer_refs = defaultdict(set)
        self.layer_info = {}
        
    def check_permissions(self):
        """Check if we have permission to read Docker directories"""
        if not self.overlay_dir.exists():
            print(f"Error: {self.overlay_dir} not found")
            return False
        if not os.access(self.overlay_dir, os.R_OK):
            print("Error: Need root permissions to read Docker directories")
            return False
        return True
    
    def get_docker_info(self):
        """Get Docker system information"""
        try:
            result = subprocess.run(['docker', 'system', 'df'], 
                                  capture_output=True, text=True)
            if result.returncode == 0:
                return result.stdout
        except FileNotFoundError:
            pass
        return "Docker command not available"
    
    def get_layer_size(self, layer_path):
        """Calculate layer size in bytes"""
        diff_path = layer_path / "diff"
        if not diff_path.exists():
            return 0
        
        total_size = 0
        try:
            for root, dirs, files in os.walk(diff_path):
                for file in files:
                    file_path = Path(root) / file
                    try:
                        total_size += file_path.stat().st_size
                    except (OSError, FileNotFoundError):
                        continue
        except PermissionError:
            return 0
        return total_size
    
    def format_size(self, size_bytes):
        """Format size in human readable format"""
        for unit in ['B', 'KB', 'MB', 'GB', 'TB']:
            if size_bytes < 1024:
                return f"{size_bytes:.1f}{unit}"
            size_bytes /= 1024
        return f"{size_bytes:.1f}PB"
    
    def analyze_layer_references(self):
        """Analyze layer references in overlay2"""
        if not self.check_permissions():
            return False
        
        # Find all layer directories
        layer_dirs = []
        for item in self.overlay_dir.iterdir():
            if item.is_dir() and len(item.name) > 10:  # Skip short link dirs
                layer_dirs.append(item)
        
        print(f"Found {len(layer_dirs)} layer directories")
        
        # Analyze each layer
        for layer_path in layer_dirs:
            layer_id = layer_path.name
            
            # Get layer info
            diff_path = layer_path / "diff"
            link_path = layer_path / "link"
            lower_path = layer_path / "lower"
            
            self.layer_info[layer_id] = {
                'has_diff': diff_path.exists(),
                'size': self.get_layer_size(layer_path),
                'link': link_path.read_text().strip() if link_path.exists() else None,
                'lower_layers': []
            }
            
            # Read lower layers (dependencies)
            if lower_path.exists():
                try:
                    lower_content = lower_path.read_text().strip()
                    lower_layers = lower_content.split(':')
                    self.layer_info[layer_id]['lower_layers'] = lower_layers
                    
                    # Count references
                    for lower_layer in lower_layers:
                        self.layer_refs[lower_layer].add(layer_id)
                except Exception as e:
                    print(f"Error reading {lower_path}: {e}")
        
        return True
    
    def print_analysis(self):
        """Print detailed layer analysis"""
        print("\n" + "="*80)
        print("DOCKER LAYER REFERENCE ANALYSIS")
        print("="*80)
        
        # Summary statistics
        total_layers = len(self.layer_info)
        total_size = sum(info['size'] for info in self.layer_info.values())
        layers_with_refs = len([lid for lid in self.layer_info.keys() 
                               if len(self.layer_refs[lid]) > 0])
        
        print(f"\nSUMMARY:")
        print(f"  Total layers: {total_layers}")
        print(f"  Total size: {self.format_size(total_size)}")
        print(f"  Layers with references: {layers_with_refs}")
        print(f"  Potential cleanup candidates: {total_layers - layers_with_refs}")
        
        # Detailed layer information
        print(f"\nDETAILED LAYER INFORMATION:")
        print("-" * 80)
        print(f"{'Layer ID':<15} {'Refs':<6} {'Size':<12} {'Dependencies':<8} {'Type'}")
        print("-" * 80)
        
        # Sort by reference count (descending) then by size
        sorted_layers = sorted(
            self.layer_info.items(),
            key=lambda x: (len(self.layer_refs[x[0]]), x[1]['size']),
            reverse=True
        )
        
        for layer_id, info in sorted_layers:
            short_id = layer_id[:12]
            ref_count = len(self.layer_refs[layer_id])
            size_str = self.format_size(info['size'])
            dep_count = len(info['lower_layers'])
            layer_type = "Layer" if info['has_diff'] else "Link"
            
            print(f"{short_id:<15} {ref_count:<6} {size_str:<12} {dep_count:<8} {layer_type}")
        
        # Show cleanup candidates
        print(f"\nCLEANUP CANDIDATES (0 references):")
        print("-" * 50)
        cleanup_size = 0
        cleanup_count = 0
        
        for layer_id, info in self.layer_info.items():
            if len(self.layer_refs[layer_id]) == 0 and info['has_diff']:
                short_id = layer_id[:12]
                size_str = self.format_size(info['size'])
                print(f"  {short_id} ({size_str})")
                cleanup_size += info['size']
                cleanup_count += 1
        
        if cleanup_count == 0:
            print("  No cleanup candidates found")
        else:
            print(f"\nPotential cleanup: {cleanup_count} layers, {self.format_size(cleanup_size)}")
        
        # Docker system info
        print(f"\nDOCKER SYSTEM INFO:")
        print("-" * 30)
        print(self.get_docker_info())

def main():
    if os.geteuid() != 0:
        print("Warning: This script works best when run as root")
        print("Some information may be incomplete without proper permissions\n")
    
    analyzer = DockerLayerAnalyzer()
    if analyzer.analyze_layer_references():
        analyzer.print_analysis()
    else:
        sys.exit(1)

if __name__ == "__main__":
    main()