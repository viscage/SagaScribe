<script>
  import '../app.css';
</script>

<div class="app-container">
  <header>
    <nav>
      <a href="/">Manuscript</a>
      <a href="/codex">Codex</a>
    </nav>
  </header>

  <main>
    <slot />
  </main>
</div>

<style>
  .app-container { max-width: 1200px; margin: 0 auto; padding: 1em; }
  header { border-bottom: 2px solid #eee; margin-bottom: 2em; padding-bottom: 1em; }
  nav { display: flex; gap: 2em; font-size: 1.2em; }
  nav a { text-decoration: none; color: #555; font-weight: bold; }
  nav a:hover { color: #000; }
</style>