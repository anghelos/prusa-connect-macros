# Prusa Connect Macros - UI/UX Guide

## Extension UI Layout

### Configuration Page (Macros)

The extension adds a "Macros" page to the Prusa Connect sidebar.

```
┌─────────────────────────────────────────────────────────┐
│                                                         │
│  Macros                                                 │
│  ───────────────────────────────────────────────────────│
│                                                         │
│  Create and manage G-code macros for your printers.    │
│                                                         │
│  ┌─────────────────────────────────────────────────┐  │
│  │ Select a printer:                               │  │
│  │ ┌─────────────────────────────────────────────┐ │  │
│  │ │ Printer 1                                 ▼ │ │  │
│  │ └─────────────────────────────────────────────┘ │  │
│  └─────────────────────────────────────────────────┘  │
│                                                         │
│  ┌─────────────────────────────────────────────────┐  │
│  │ Button label:                                   │  │
│  │ ┌─────────────────────────────────────────────┐ │  │
│  │ │ Heat Nozzle to 200°C                        │ │  │
│  │ └─────────────────────────────────────────────┘ │  │
│  └─────────────────────────────────────────────────┘  │
│                                                         │
│  ┌─────────────────────────────────────────────────┐  │
│  │ G-code command:                                 │  │
│  │ ┌─────────────────────────────────────────────┐ │  │
│  │ │ M109 S200                                   │ │  │
│  │ └─────────────────────────────────────────────┘ │  │
│  └─────────────────────────────────────────────────┘  │
│                                                         │
│  ┌──────────────────┐                                 │
│  │  Add Macro  →    │                                 │
│  └──────────────────┘                                 │
│                                                         │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  Configured Macros                                      │
│  ───────────────────────────────────────────────────────│
│                                                         │
│  ┌────────────────────────────────────────┐           │
│  │ Heat Nozzle to 200°C                   │           │
│  │ Printer: printer-1 | G-code: M109 S200│           │
│  │                                   [Send] [Delete]  │
│  └────────────────────────────────────────┘           │
│                                                         │
│  ┌────────────────────────────────────────┐           │
│  │ Heat Bed to 60°C                       │           │
│  │ Printer: printer-1 | G-code: M140 S60 │           │
│  │                                   [Send] [Delete]  │
│  └────────────────────────────────────────┘           │
│                                                         │
│  ┌────────────────────────────────────────┐           │
│  │ Home All Axes                          │           │
│  │ Printer: printer-2 | G-code: G28      │           │
│  │                                   [Send] [Delete]  │
│  └────────────────────────────────────────┘           │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

## Component Breakdown

### 1. **Printer Selection Section**
- Dropdown menu to select target printer
- Populated from Prusa Connect's printer fleet
- Required before creating a macro

### 2. **Macro Creation Form**
- **Button Label Input**: Display text shown on the button
  - Example: "Heat Nozzle to 200°C"
  - User-friendly, can be any text
  
- **G-code Input**: The actual G-code command
  - Example: "M109 S200"
  - Multi-line support for complex commands
  - Monospace font for clarity

- **Add Macro Button**: Submits the form
  - Disabled until all required fields filled
  - Disabled during submission
  - Shows loading state

### 3. **Macro List Section**
- Displays all configured macros
- Each macro card shows:
  - **Label**: The button's display text (bold)
  - **Details**: Printer assignment and G-code preview
  - **Actions**: Send and Delete buttons

## User Workflows

### Creating a Macro

1. **Select Printer**
   - Click printer dropdown
   - Choose target printer from list

2. **Enter Details**
   - Type button label (what users see)
   - Enter G-code command

3. **Create**
   - Click "Add Macro"
   - Macro appears in list immediately
   - Form resets for next macro

### Sending a Macro

1. **Locate Macro**
   - Find macro in the list
   - Identify by label

2. **Execute**
   - Click "Send" button
   - G-code sent to specified printer
   - Confirmation feedback shown

### Managing Macros

**Update**: Delete old, create new with same name
**Organize**: Use descriptive labels for different operations
**Delete**: Click delete button, macro removed immediately

## Component Types

### UI Components Used
- **Select**: Printer dropdown
- **Input**: Button label text field
- **Textarea**: G-code command editor
- **Button**: Actions (Add, Send, Delete)
- **Card**: Macro list items
- **FaultAlert**: Error messages
- **PageHeader**: Page title

### Styling
- Uses Prusa Connect component library
- Tailwind CSS for responsive design
- Dark mode support
- Accessible color contrast

## Validation

### Client-Side (UI)
- ✓ Printer required
- ✓ Button label required
- ✓ G-code required
- ✓ Shows validation errors inline

### Server-Side (API)
- ✓ Required fields validation
- ✓ G-code format checking
- ✓ Printer ID verification
- ✓ Error responses with codes

## Status & Feedback

### Loading States
- Spinner shown while fetching macros
- Buttons disabled during submission
- Clear loading message if no macros

### Success Feedback
- Macro appears in list immediately after creation
- Confirmation shown after sending macro
- Form clears after successful submission

### Error Handling
- Error alerts shown at top of page
- Clear error messages describe the problem
- Errors auto-dismiss or can be dismissed manually
- Failed operations allow retry

## Responsive Design

The UI adapts to different screen sizes:

- **Desktop** (1200px+):
  - Form and list side-by-side when possible
  - Full-width cards

- **Tablet** (768px - 1199px):
  - Stacked layout
  - Optimized for touch

- **Mobile** (< 768px):
  - Full-width forms
  - Touch-friendly button sizes
  - Collapsible sections if needed

## Accessibility

- Proper form labels
- Keyboard navigation support
- Error messages in screen reader format
- Color not the only indicator
- Sufficient color contrast ratios
- Buttons have clear labels

## Common Use Cases

### Scenario 1: Quick Temperature Control
```
Printer: Prusa i3 MK3S+
Macro 1: "Heat to 200" → M109 S200
Macro 2: "Heat Bed" → M140 S60
Macro 3: "Cool Down" → M104 S0
```

### Scenario 2: Maintenance Operations
```
Printer: Prusa XL
Macro 1: "Home All" → G28
Macro 2: "Level Bed" → G29
Macro 3: "Nozzle Clean" → G12
```

### Scenario 3: Multi-Printer Setup
```
Printer 1 Macros:
  - "PLA Settings"
  - "PETG Settings"

Printer 2 Macros:
  - "Support Material Settings"
  - "High Temperature Setup"
```

## Future Enhancements

Potential UI improvements:

1. **Macro Categories**: Group related macros
   ```
   Temperature Control
   ├─ Heat Nozzle
   ├─ Heat Bed
   └─ Cool Down
   
   Maintenance
   ├─ Home All
   ├─ Level Bed
   └─ Clean Nozzle
   ```

2. **Macro Favorites**: Pin frequently used macros
3. **Quick Access**: Floating action buttons on printer page
4. **Macro Preview**: Show macro details before execution
5. **Execution History**: Log of recent macro runs
6. **Macro Sharing**: Export/import macro sets
7. **Templates**: Pre-built macro templates

## Keyboard Shortcuts

Potential future shortcuts:
- `Ctrl+N`: New macro
- `Ctrl+S`: Save macro
- `Delete`: Remove macro
- `Enter`: Send macro
- `Esc`: Cancel operation

## Mobile Experience

On mobile devices, the UI provides:
- Touch-friendly buttons (48px minimum)
- Swipe to dismiss confirmations
- Bottom sheets for dropdowns
- Optimized spacing
- One-handed navigation where possible
