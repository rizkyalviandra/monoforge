import { mount } from 'svelte';

import App from './app/App.svelte';
import './shared/styles/global.css';

const target = document.getElementById('root');
if (!target) {
  throw new Error('Missing #root element in index.html');
}

export default mount(App, { target });
