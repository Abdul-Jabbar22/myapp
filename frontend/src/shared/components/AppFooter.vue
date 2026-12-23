<script setup lang="ts">
const year = new Date().getFullYear();
</script>

<template>
  <footer class="app-footer">
    <span>© {{ year }} <b>MyERP</b>. All rights reserved.</span>
    <span class="footer-meta"><i class="footer-status-dot"></i> Local workspace <span class="footer-divider">·</span> Secure desktop environment</span>
  </footer>
</template>
