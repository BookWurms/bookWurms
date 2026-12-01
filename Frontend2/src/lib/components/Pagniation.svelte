<div class="pagination">
  <a href="#">&laquo;</a>
  <a class="active" href="#">1</a>
  <a href="#">2</a>
  <a href="#">3</a>
  <a href="#">4</a>
  <a href="#">5</a>
  <a href="#">6</a>
  <a href="#">&raquo;</a>
</div>

<style>
.pagination a {
  color: black;
  float: left;
  padding: 8px 16px;
  text-decoration: none;
  transition: background-color .3s;
	margin-top: 50px;
	margin-bottom: 50px;
}

.pagination a.active {
  background-color: sienna;
  color: white;
}

.pagination a:hover:not(.active) {background-color: #ddd;}
</style>