# aws-certified-cloud-practitioner-questions_CLF_C02
A Golang application for practising AWS Cloud Practitioner exam topics. Run quizzes locally in Docker or deploy on an EC2 instance to gain hands-on experience with AWS.

It is designed to help learners prepare for the **AWS Certified Cloud Practiioner (CLF-02)** exam with over 1000 questions.


## Running the Application

### Locally
To run the application locally you will need to install [Docker](https://docs.docker.com/engine/install/) in your system. To launch the application/container you can run (`sudo` may be required) `docker compose up --build` or with the `DOCKER_BUILDKIT=0` to print the command output when building the container. Finally, open your browser at `localhost:45000` and select the set of questions you want to practise.


### AWS EC2
You can deploy the application on **AWS EC2** to gain hands-on experience with **AWS** infrastructure. To do that so, you could either manually install the application on the **EC2 Instance** following the steps for [Locally](#locally) or creating e.g. a **GitHub Action Workflow**, so every time you update any of the questions and merge them, the application will be automatically deployed on your **EC2 Instance**. As long as the **IP** of your instance doesn't change (i.e. instance is not stopped/started).


* First, create an **AWS EC2** and open the **ports:** **22** (`SSH`), **80** (`HTTP`), and **45000** (`our app`).
* Second, create an **AWS ECR** repository (`Container Registry`) e.g. `aws ecr create-repository --repository-name <your_name> --region <your_region>`.
* Third, create an **IAM** user (e.g. `github-actions-user`) with the following two policies: i) `EC2InstanceConnect` and ii) `AmazonEC2ContainerRegistryFullAccess` (or through a **security group**).
* Fourth, `ssh` to the **EC2 Instance** and run `aws configure` with the `user access key` and `user secret`.

Use as a guide the **template** below for creating the **GitHub Action/Workflow**, please update the `secrets` and the `env` values based on your settings. For example, the following `secrets` for the `template example` can be specified in the `Settings >> Secrets & Variables >> Actions` (**GitHub**): i) `AWS_ACCESS_KEY_ID`, ii) `AWS_SECRET_ACCESS_KEY`, and iii) `EC2_SSH_PRIVATE_KEY`.


```
name: Build and Deploy to EC2

on:
  push:
    branches: [ "main" ]

env:
  AWS_REGION: <region e.g. eu-west-2>
  ECR_REPOSITORY: <your-ecr-repository>
  INSTANCE_IP: <instance-public-ip>
  INSTANCE_USER: ec2-user
  KEY_NAME: <my-ec2-key>
  AWS_DEFAULT_REGION: <default region e.g. eu-west-2>

jobs:
  build-and-deploy:
    name: Build, Push, and Deploy
    runs-on: ubuntu-latest

    steps:
    - name: Checkout Repository
      uses: actions/checkout@v4

    - name: Configure AWS Credentials
      uses: aws-actions/configure-aws-credentials@v4
      with:
        aws-access-key-id: ${{ secrets.AWS_ACCESS_KEY_ID }}
        aws-secret-access-key: ${{ secrets.AWS_SECRET_ACCESS_KEY }}
        aws-region: ${{ env.AWS_REGION }}

    - name: Login to Amazon ECR
      id: ecr-login
      uses: aws-actions/amazon-ecr-login@v2

    - name: Build, Tag, and Push Docker Image
      id: build-push
      env:
        ECR_REGISTRY: ${{ steps.ecr-login.outputs.registry }}
        IMAGE_TAG: ${{ github.sha }}
      run: |
        docker build -t $ECR_REGISTRY/$ECR_REPOSITORY:$IMAGE_TAG .
        docker push $ECR_REGISTRY/$ECR_REPOSITORY:$IMAGE_TAG
        echo "image=$ECR_REGISTRY/$ECR_REPOSITORY:$IMAGE_TAG" >> $GITHUB_OUTPUT

    - name: Setup SSH Key for EC2
      run: |
        mkdir -p $HOME/.ssh
        echo "${{ secrets.EC2_SSH_PRIVATE_KEY }}" > $HOME/.ssh/$KEY_NAME.pem
        chmod 600 $HOME/.ssh/$KEY_NAME.pem
      env:
        KEY_NAME: my-ec2-key

    - name: Deploy to EC2
      run: |
        # SSH into the EC2 instance and run the necessary commands
        ssh -o StrictHostKeyChecking=no -i $HOME/.ssh/$KEY_NAME.pem $INSTANCE_USER@$INSTANCE_IP << EOF
          # Authenticate Docker with AWS ECR
          aws ecr get-login-password --region $AWS_REGION | docker login --username AWS --password-stdin $ECR_REGISTRY

          # Pull the latest image from ECR
          docker pull ${{ steps.build-push.outputs.image }}

          # Stop and remove the old container, if it exists
          docker stop aws-cloudpractitioner-golang || true
          docker rm aws-cloudpractitioner-golang || true

          # Run the new container
          docker run -d -p 45000:8080 --name aws-cloudpractitioner-golang ${{ steps.build-push.outputs.image }}
        EOF
      env:
        AWS_REGION: ${{ env.AWS_REGION }}
        ECR_REGISTRY: ${{ steps.ecr-login.outputs.registry }}
        IMAGE_TAG: ${{ github.sha }}
        EC2_SSH_PRIVATE_KEY: ${{ secrets.EC2_SSH_PRIVATE_KEY }}  # Make sure EC2 private key is passed correctly
```


## Application structure / Further development

* The `app/config/` folder includes the `YAML` files with the questions. A user can add more questions by updating an existing file or by creating a new file with a name `exam_x.yaml` [recommended].
* The template for the question files (`exam_x.yaml`) is as follows (dictionary):
```
questions:
  - question: "Question typed by the user"
    options:
      - "Option A"
      - "Option B"
      - "Option C"
    answer: "Option B"
    info: "Interesting fact added by the user (related to the question)."
    did_you_know:
      - "Extra info or facts"
      - "Extra info or facts B"
```

* In the case of multiple choice, the template is as follows:
```
questions:
  - question: "Question typed by the user? (Select THREE)"
    options:
      - "Option A"
      - "Option B"
      - "Option C"
      - "Option D"
      - "Option E"
    answer: "Option B##Option A##Option D"
    info: "Interesting fact added by the user (related to the question)."
    did_you_know:
      - "Extra info or facts"
      - "Extra info or facts B"
```

**Notes**
* The user can add as many options as needed.
* The answer text should contain the correct answer and should match exactly one of the options (no extra whitespaces or characters).
* The `did_you_know` section is a list, with some additional information about the question. It can have 1 or more elements.
* For a multiple choice question the format should be as the one seen below, where the `answer` field should contain all the correct answers (as mentioned in the question) and separated by `##`.


### Contributing
Contributions, suggestions, and improvements are **more than welcome**!

If you would like to contribute:

1. **Fork the repository** and create your own branch.
2. **Add new questions**, improve existing ones, or fix typos.
3. **Submit a pull request** with a clear description of your changes.

**Guidelines:**
- Ensure all questions are **study/practice content only** and do **not include actual exam questions**.
- Keep question formatting consistent (`YAML`/Markdown format used in the repo).
- If adapting questions from external sources, please **credit the source** in the `source` field or a comment.


### Sources
Some practice questions in this repository have been adapted or inspired by the following sources:
* [kananinirav](https://github.com/kananinirav/AWS-Certified-Cloud-Practitioner-Notes)
* [Ditectrev](https://github.com/Ditectrev/Amazon-Web-Services-AWS-Certified-Cloud-Practitioner-CLF-C02-Practice-Tests-Exams-Questions-Answers)
* **AWS Training Notes, DigitalCloud**
* **Udemy**
* [AWS Documentation](https://docs.aws.amazon.com/)
* [AWS skillbuilder](https://skillbuilder.aws/category/exam-prep/cloud-practitioner-foundational)
* [w3schools](https://www.w3schools.com/aws/aws_quiz.php)

***Disclaimer*** *This repository contains a **mixture of original questions** and questions **adapted or inspired** by various public resources (see sources list). All content is for **study purposes only** and does **not contain actual exam questions**.*