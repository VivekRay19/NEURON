// ============================================================================
// WORKLOAD INTELLIGENCE UTILITY FUNCTIONS
// Shared helper functions for the Workload Intelligence page
// ============================================================================

import {
  CheckCircle,
  XCircle,
  HelpCircle,
  AlertTriangle,
  Zap,
  TrendingUp,
} from 'lucide-react'

// ============================================================================
// TYPE DEFINITIONS
// ============================================================================

export interface OutcomeBadge {
  icon: any
  class: string
  label: string
  color: string
}

export interface SeverityBadge {
  class: string
}

export interface ClassificationBadge {
  icon: any
  class: string
  label: string
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

export function getOutcomeBadge(outcome: string): { icon: any, class: string, label: string, color: string } {
  const badges: Record<string, { icon: any, class: string, label: string, color: string }> = {
    compatible_and_beneficial: { icon: CheckCircle, class: 'badge-success', label: 'Compatible & Beneficial', color: 'green' },
    compatible_potentially_beneficial: { icon: Zap, class: 'badge-warning', label: 'Potentially Beneficial', color: 'yellow' },
    compatible_not_beneficial: { icon: HelpCircle, class: 'badge-info', label: 'Compatible Not Beneficial', color: 'blue' },
    compatible_execution_ready: { icon: CheckCircle, class: 'badge-success', label: 'Execution Ready', color: 'green' },
    not_partitionable: { icon: XCircle, class: 'badge-neutral', label: 'Not Partitionable', color: 'gray' },
    partitionable_not_retry_safe: { icon: AlertTriangle, class: 'badge-warning', label: 'Not Retry Safe', color: 'orange' },
    resource_constrained: { icon: AlertTriangle, class: 'badge-warning', label: 'Resource Constrained', color: 'orange' },
    security_restricted: { icon: AlertTriangle, class: 'badge-error', label: 'Security Restricted', color: 'red' },
    version_incompatible: { icon: XCircle, class: 'badge-error', label: 'Version Incompatible', color: 'red' },
    missing_capability: { icon: XCircle, class: 'badge-error', label: 'Missing Capability', color: 'red' },
    adapter_unavailable: { icon: HelpCircle, class: 'badge-info', label: 'Adapter Unavailable', color: 'blue' },
    workload_unsupported: { icon: XCircle, class: 'badge-neutral', label: 'Workload Unsupported', color: 'gray' },
    application_not_recognized: { icon: HelpCircle, class: 'badge-info', label: 'Not Recognized', color: 'blue' },
  }
  return badges[outcome] || badges.application_not_recognized
}

export function getSeverityBadge(severity: string): { class: string } {
  const badges: Record<string, { class: string }> = {
    critical: { class: 'badge-error' },
    error: { class: 'badge-error' },
    warning: { class: 'badge-warning' },
    info: { class: 'badge-info' },
  }
  return badges[severity] || { class: 'badge-info' }
}

export function getBenefitClassificationBadge(classification: string): { icon: any, class: string, label: string } {
  const badges: Record<string, { icon: any, class: string, label: string }> = {
    highly_beneficial: { icon: TrendingUp, class: 'badge-success', label: 'Highly Beneficial' },
    beneficial: { icon: TrendingUp, class: 'badge-success', label: 'Beneficial' },
    marginally_beneficial: { icon: Zap, class: 'badge-warning', label: 'Marginally Beneficial' },
    not_beneficial: { icon: XCircle, class: 'badge-neutral', label: 'Not Beneficial' },
    uncertain: { icon: HelpCircle, class: 'badge-info', label: 'Uncertain' },
  }
  return badges[classification] || badges.uncertain
}

export function getPotentialLabel(potential: string): string {
  const labels: Record<string, string> = {
    ready: 'Ready',
    potential: 'Potential',
    not_supported: 'Not Supported',
    unknown: 'Unknown',
    active: 'Active',
  }
  return labels[potential] || potential
}

export function formatStrategy(strategy: string): string {
  return strategy.split('_').map(s => s.charAt(0).toUpperCase() + s.slice(1)).join(' ')
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes < 1024) return `${bytes || 0} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`
}

export function formatDuration(sec: number): string {
  if (!sec || sec < 60) return `${Math.round(sec)}s`
  if (sec < 3600) return `${Math.round(sec / 60)}m`
  if (sec < 86400) return `${(sec / 3600).toFixed(1)}h`
  return `${(sec / 86400).toFixed(1)}d`
}