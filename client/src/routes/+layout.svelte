<script lang="ts">
	import favicon from '$lib/assets/favicon.svg';

	let { children } = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

<nav class="navbar">
	<a href="/">Home</a>
	<nav class="subnav">
		<button class="subnavbtn">About</button>
		<nav class="subnav-content">
			<a href="/">This App</a>
			<a href="/">The Universe</a>
		</nav>
	</nav>
	<nav class="subnav">
		<button class="subnavbtn">Component Showcase</button>
		<nav class="subnav-content">
			<a href="/">Loading Bar</a>
			<a href="/">Counter</a>
		</nav>
	</nav>
	<nav class="subnav">
		<button class="subnavbtn">Calling External APIs</button>
		<nav class="subnav-content">
			<a href="/">Random Posts</a>
			<a href="/">Weather Reports</a>
		</nav>
	</nav>
</nav>

{@render children()}

<style>
	.navbar {
		overflow: hidden;
		background-color: #181825;
		padding: 0;
		margin: 0;
	}

	nav a {
		float: left;
		font-size: 16px;
		display: block;
		text-align: center;
		padding: 1em;
		text-decoration: none;
		color: #cdd6f4;
	}

	.subnav {
		float: left;
		overflow: hidden;
	}

	.subnav .subnavbtn {
		border: none;
		outline: none;
		color: #cdd6f4;
		background-color: inherit;
		font-family: inherit;
		font-size: 16px;
		padding: 1em;
		margin: 0;
	} /* Add a red background color to navigation links on hover */

	.navbar a:hover,
	.subnav:hover .subnavbtn {
		background-color: #6c7086;
	}

	.subnav-content {
		display: none;
		position: absolute;
		left: 0;
		background-color: #6c7086;
		width: 100%;
		z-index: 1;
	}

	/* Style the subnav links */
	.subnav-content a {
		float: left;
		color: #cdd6f4;
		text-decoration: none;
	}

	/* Add a grey background color on hover */
	.subnav-content a:hover {
		background-color: #9399b2;
		color: #a6e3a1;
	}

	/* When you move the mouse over the subnav container, open the subnav content */
	.subnav:hover .subnav-content {
		display: block;
	}
</style>
