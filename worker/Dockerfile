FROM python:3.12-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY investgraph_worker ./investgraph_worker

ENV PYTHONUNBUFFERED=1

CMD ["python", "-m", "investgraph_worker.main"]
