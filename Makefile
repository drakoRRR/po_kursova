DATA_DIR := testdata
URLS := \
  https://zenodo.org/records/3360392/files/D1.7GB.zip?download=1 \
  https://zenodo.org/records/3360392/files/D184MB.zip?download=1 \
  https://zenodo.org/records/3360392/files/D1GB.zip?download=1 \
  https://zenodo.org/records/3360392/files/D357MB.zip?download=1 \
  https://zenodo.org/records/3360392/files/D670MB.zip?download=1

FILES := $(addprefix $(DATA_DIR)/, $(notdir $(basename $(URLS))))

.PHONY: all download clean

all: download

download-data: $(FILES)

$(DATA_DIR)/%:
	mkdir -p $(DATA_DIR)
	curl -L -o $@.zip "https://zenodo.org/records/3360392/files/$*.zip?download=1"

clean-data:
	rm -rf $(DATA_DIR)

lint:
	golangci-lint run -v --fix