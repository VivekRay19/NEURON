// NEURON Design System Tokens
// Based on the NEURON Desktop Design Specification (Page 3)

// Color Palette
export const colors = {
  // Primary Colors
  primary: '#A855F7',
  primaryDark: '#7C3AED',
  accent: '#C084FC',
  
  // Background & Surface
  background: '#0B0714',
  surface: '#151021',
  border: '#2A1F3F',
  
  // Text
  textPrimary: '#F3F4F6',
  textSecondary: '#A1A1AA',
  textMuted: '#6B6B6B',
  
  // Status Colors
  success: '#22C55E',
  warning: '#EAB308',
  error: '#EF4444',
  info: '#3B82F6',
  
  // Role Colors
  hostRole: '#A855F7',
  workerRole: '#22C55E',
  
  // Component Specific
  cardBackground: '#151021',
  cardBorder: '#2A1F3F',
  inputBackground: '#2A1F3F',
  inputBorder: '#3A2E4F',
  inputFocusBorder: '#A855F7',
  inputFocusRing: 'rgba(168, 85, 247, 0.3)',
  
  // Hover/Active States
  hoverBackground: '#2A1F3F',
  activeBackground: '#3A2E4F',
  disabledOpacity: 0.5,
};

// Typography
export const typography = {
  fontFamily: {
    primary: "'Inter', system-ui, sans-serif",
    mono: "'JetBrains Mono', 'Fira Code', monospace",
  },
  
  fontSize: {
    xs: '0.75rem',    // 12px
    sm: '0.875rem',   // 14px
    base: '1rem',     // 16px
    lg: '1.125rem',   // 18px
    xl: '1.25rem',    // 20px
    '2xl': '1.5rem',  // 24px
    '3xl': '1.875rem', // 30px
    '4xl': '2.25rem',  // 36px
  },
  
  fontWeight: {
    regular: 400,
    medium: 500,
    semiBold: 600,
    bold: 700,
  },
  
  lineHeight: {
    tight: 1.25,
    normal: 1.5,
    relaxed: 1.75,
  },
  
  letterSpacing: {
    tight: '-0.02em',
    normal: '0',
    wide: '0.02em',
  },
};

// Spacing (8px base system)
export const spacing = {
  0: '0',
  1: '0.25rem',  // 4px
  2: '0.5rem',   // 8px
  3: '0.75rem',  // 12px
  4: '1rem',     // 16px
  5: '1.25rem',  // 20px
  6: '1.5rem',   // 24px
  8: '2rem',     // 32px
  10: '2.5rem',  // 40px
  12: '3rem',    // 48px
  16: '4rem',    // 64px
  20: '5rem',    // 80px
  24: '6rem',    // 96px
};

// Border Radius
export const borderRadius = {
  none: '0',
  sm: '0.25rem',   // 4px
  md: '0.5rem',    // 8px
  lg: '0.75rem',   // 12px
  xl: '1rem',      // 16px
  '2xl': '1.5rem', // 24px
  full: '9999px',
};

// Shadows
export const shadows = {
  none: 'none',
  sm: '0 1px 2px 0 rgba(0, 0, 0, 0.05)',
  md: '0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06)',
  lg: '0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05)',
  xl: '0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04)',
  '2xl': '0 25px 50px -12px rgba(0, 0, 0, 0.25)',
  inner: 'inset 0 2px 4px 0 rgba(0, 0, 0, 0.06)',
  // NEURON specific
  glow: '0 0 20px rgba(168, 85, 247, 0.3)',
  glowStrong: '0 0 40px rgba(168, 85, 247, 0.5)',
};

// Transitions
export const transitions = {
  fast: '150ms ease',
  normal: '200ms ease',
  slow: '300ms ease',
};

// Z-Index
export const zIndex = {
  hide: -1,
  base: 0,
  dropdown: 100,
  sticky: 200,
  fixed: 300,
  modalBackdrop: 400,
  modal: 500,
  popover: 600,
  tooltip: 700,
  toast: 800,
};

// Breakpoints
export const breakpoints = {
  sm: '640px',
  md: '768px',
  lg: '1024px',
  xl: '1280px',
  '2xl': '1536px',
};

// Component Specific Tokens
export const components = {
  button: {
    height: {
      sm: '2rem',      // 32px
      md: '2.5rem',    // 40px
      lg: '3rem',      // 48px
    },
    padding: {
      sm: '0.5rem 1rem',
      md: '0.75rem 1.5rem',
      lg: '1rem 2rem',
    },
    fontSize: {
      sm: '0.875rem',
      md: '1rem',
      lg: '1.125rem',
    },
    borderRadius: '0.75rem', // 12px
  },
  
  input: {
    height: '2.5rem',    // 40px
    padding: '0 1rem',
    fontSize: '1rem',
    borderRadius: '0.75rem', // 12px
  },
  
  card: {
    padding: '1.5rem',   // 24px
    borderRadius: '1rem',  // 16px
    borderWidth: '1px',
  },
  
  badge: {
    height: '1.5rem',    // 24px
    padding: '0.25rem 0.75rem',
    fontSize: '0.75rem',
    borderRadius: '9999px',
  },
  
  sidebar: {
    width: {
      collapsed: '5rem',   // 80px
      expanded: '18rem',   // 288px
    },
    itemHeight: '2.5rem',  // 40px
    itemGap: '0.125rem',   // 2px
  },
  
  kpiCard: {
    padding: '1.5rem',   // 24px
    borderRadius: '1rem',  // 16px
  },
  
  progressBar: {
    height: '0.5rem',    // 8px
    borderRadius: '9999px',
  },
};

// Export all tokens as a single object for easy importing
export const tokens = {
  colors,
  typography,
  spacing,
  borderRadius,
  shadows,
  transitions,
  zIndex,
  breakpoints,
  components,
};

export default tokens;