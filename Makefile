BINARY = tiny-facematch
SRC = main.go
IMAGES_DIR = ./images
MODELS_DIR = ./models

.PHONY: dl-models build test clean

all: clean dl-models build

dl-models:
	@echo "Downloading models..."
	mkdir -p $(MODELS_DIR)
	wget -P $(MODELS_DIR) https://github.com/Kagami/go-face-testdata/raw/master/models/shape_predictor_5_face_landmarks.dat
	wget -P $(MODELS_DIR) https://github.com/Kagami/go-face-testdata/raw/master/models/dlib_face_recognition_resnet_model_v1.dat
	wget -P $(MODELS_DIR) https://github.com/Kagami/go-face-testdata/raw/master/models/mmod_human_face_detector.dat

build: $(SRC)
	@echo "Building $(BINARY)..."
	go build -ldflags="-s -w" -o $(BINARY) $(SRC)

test: $(BINARY)
	@echo "Running $(BINARY) with test arguments..."
	./$(BINARY) $(IMAGES_DIR)/face01.jpeg $(IMAGES_DIR)/face04.jpeg

clean:
	@echo "Cleaning..."
	rm -f $(BINARY)

