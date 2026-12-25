deploy-images:
	gsutil cp -n -r ./images/* gs://george-moura-site.appspot.com/
deploy-podcast:
	gsutil cp -n -r ./podcast/* gs://george-moura-site.appspot.com/podcast/
deploy: deploy-images deploy-podcast
	./scripts/deploy
tests:
	./scripts/run_tests.sh
serve:
	./scripts/serve.sh
start: serve
