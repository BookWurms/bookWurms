<script>
	import LegalContact from "../LegalContact.svelte";

	let { data } = $props();
</script>

<svelte:head>
	<title>Privacy Policy – bookWurms</title>
</svelte:head>

<h1>Privacy Policy</h1>
<p class="updated">Last updated: {data.legal.lastUpdated}</p>

<p>
	This policy explains which personal data bookWurms processes, why, and
	what rights you have. We follow the EU General Data Protection
	Regulation (GDPR / DSGVO) and the German data protection laws (BDSG,
	TDDDG). Our principle: we collect only what the site needs to work.
	There is no tracking, no advertising and no selling of data.
</p>

<h2>1. Who is responsible</h2>
<LegalContact legal={data.legal} />
<p>
	bookWurms is a non-commercial student project. We are not required to
	appoint a data protection officer. For all privacy questions, contact
	us at the address above.
</p>

<h2>2. Visiting the website (server logs)</h2>
<p>
	Each time you open a page, our server automatically records technical
	data: your IP address, date and time, the requested page, the HTTP
	method, the response status and the response time. We need this data
	to deliver the website, find errors and defend against attacks.
</p>
<ul>
	<li><b>Legal basis:</b> Art. 6 (1) (f) GDPR (legitimate interest in a secure, working website).</li>
	<li><b>Storage:</b> log files are rotated automatically: we keep at most 30 MB of logs (3 files of 10 MB), and the oldest entries are deleted as soon as this limit is reached. All logs are also deleted when the application is redeployed.</li>
</ul>

<h2>3. Your account</h2>
<p>When you register, we store:</p>
<ul>
	<li>your email address (for login and contacting you about your account),</li>
	<li>your password, only as a secure hash (Argon2id); it is sent to our server over an encrypted connection, checked against our password rules and then hashed right away; we never store or log the plain password,</li>
	<li>your role (user or admin) and the date your account was created and last changed.</li>
</ul>
<ul>
	<li><b>Legal basis:</b> Art. 6 (1) (b) GDPR (providing the service you signed up for).</li>
	<li><b>Storage:</b> until you delete your account.</li>
</ul>

<h2>4. Cookies</h2>
<p>
	We use exactly <b>one</b> cookie: <code>__Host-session_token</code>. It
	keeps you logged in and expires after 24 hours or when you log out. On
	our server we only store a hash of it, together with your user ID and
	the expiry time. Expired sessions are deleted automatically.
</p>
<p>
	This cookie is strictly necessary for the service you request, so we do
	not need your consent (§ 25 (2) No. 2 TDDDG). That is why there is no
	cookie banner. We do not use analytics, tracking or advertising cookies.
</p>

<h2>5. Your profile and social features</h2>
<p>Depending on what you use, we store the content you create:</p>
<ul>
	<li>profile information: username, profile picture, bio and "currently reading" status,</li>
	<li>your library, reading history and book reviews,</li>
	<li>posts, comments and likes in the feed,</li>
	<li>your friends list and friend requests,</li>
	<li>chat messages between you and your friends,</li>
	<li>your online/offline status, which is shown to your friends.</li>
</ul>
<p>
	Your profile, library, posts and reviews are visible to other logged-in
	users. Chat messages are only visible to you and the person you write
	with, and to administrators if needed to handle a report of abuse. Chat
	messages are stored on our server and are not end-to-end encrypted.
</p>
<ul>
	<li><b>Legal basis:</b> Art. 6 (1) (b) GDPR (providing the social features).</li>
	<li><b>Storage:</b> until you delete the content or your account.</li>
</ul>

<h2>6. Uploaded files</h2>
<p>
	If you upload files (for example a profile picture, e-books or PDFs),
	we store them on our server. Only you and the people you share them
	with can access them. You can delete your uploads at any time.
</p>
<ul>
	<li><b>Legal basis:</b> Art. 6 (1) (b) GDPR.</li>
</ul>

<h2>7. Book search with Open Library</h2>
<p>
	To find books, we use
	<a href="https://openlibrary.org" target="_blank" rel="noopener noreferrer">Open Library</a>,
	a service of the Internet Archive, 300 Funston Avenue, San Francisco, CA 94118, USA.
</p>
<ul>
	<li>
		<b>Search:</b> our server sends your search term to Open Library. Your
		IP address and account data are not transmitted.
	</li>
	<li>
		<b>Cover images:</b> book covers are loaded directly from
		<code>covers.openlibrary.org</code>. Your browser connects to their
		server, which receives your IP address.
	</li>
</ul>
<p>
	The USA does not provide a level of data protection equal to the EU.
	See the
	<a href="https://archive.org/about/terms.php" target="_blank" rel="noopener noreferrer">Internet Archive's privacy policy</a>
	for details.
</p>
<ul>
	<li><b>Legal basis:</b> Art. 6 (1) (f) GDPR (legitimate interest in offering a book search with covers).</li>
</ul>

<h2>8. Who receives your data</h2>
<p>
	We do not sell or share your data with anyone, except Open Library as
	described above and where we are legally obliged to (for example a
	court order). We do not use your data for advertising or automated
	decision-making.
</p>

<h2>9. Hosting</h2>
<p>
	bookWurms runs on our own server. All data (database, files, logs) stays
	on this server.
</p>

<h2>10. Security</h2>
<p>
	All connections are encrypted with HTTPS. Passwords are stored only as
	hashes, and session cookies cannot be read by JavaScript (HttpOnly,
	Secure, SameSite).
</p>

<h2>11. Minimum age</h2>
<p>
	You must be at least 16 years old to create an account. We do not
	knowingly process data of younger children.
</p>

<h2>12. Your rights</h2>
<p>Under the GDPR you have the right to:</p>
<ul>
	<li>access the data we store about you (Art. 15),</li>
	<li>have incorrect data corrected (Art. 16),</li>
	<li>have your data deleted (Art. 17),</li>
	<li>restrict processing (Art. 18),</li>
	<li>receive your data in a portable format (Art. 20),</li>
	<li>object to processing based on legitimate interest (Art. 21),</li>
	<li>withdraw any consent you gave, with effect for the future (Art. 7 (3)).</li>
</ul>
<p>
	To use these rights, email us at
	<a href="mailto:{data.legal.email}">{data.legal.email}</a>. You can also delete
	your account yourself in the settings.
</p>
<p>
	You also have the right to complain to a data protection supervisory
	authority (Art. 77 GDPR), for example the one in the German state where
	you live.
</p>

<h2>13. Changes</h2>
<p>
	When we add features or change how we process data, we update this
	policy. The current version is always on this page.
</p>
