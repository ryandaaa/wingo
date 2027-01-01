# Bloom design language

WinGo explores a calmer, more expressive desktop without sacrificing ordinary Windows behavior. The interface is native Go and Win32, not an embedded webpage. The Windows-managed title bar and frame remain native, while WinGo draws its own interior controls.

- A thin top bar in temporary shell mode, rather than a large floating dock. The active application sits left, the centered clock remains geometrically centered, and utility controls sit right.
- Onest typography, Lucide icons, configurable accent colors, monochrome dark surfaces and restrained motion.
- Purposeful controls: no redundant app headings inside native title bars, no decorative metadata separators, contextual empty states, and stable hit targets.
- Files adopts vertical tabs, numbered compact mode, responsive equal-width Miller columns, breadcrumbs and an independent Details panel.
- Rich native utilities share the Bloom palette without forcing unrelated apps into the same generic layout.
- Keyboard, hover, layout, high-DPI and reduced-motion behavior are tested alongside accessibility. More physical interaction validation is needed.

The [README showcase](../README.md) contains actual renderer output with sample data. It is not a representation of runtime performance or hardware validation.
