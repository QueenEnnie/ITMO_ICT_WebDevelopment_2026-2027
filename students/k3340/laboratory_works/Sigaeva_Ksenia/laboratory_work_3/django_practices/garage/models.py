from django.db import models


class Owner(models.Model):
    name = models.CharField(max_length=100)
    cars = models.ManyToManyField("Car", through="Ownership", related_name="owners")

    def __str__(self):
        return self.name


class License(models.Model):
    owner = models.OneToOneField(Owner, on_delete=models.CASCADE, related_name="license")
    number = models.CharField(max_length=30, unique=True)
    issued_at = models.DateField()

    def __str__(self):
        return self.number


class Car(models.Model):
    brand = models.CharField(max_length=100)
    model = models.CharField(max_length=100)
    color = models.CharField(max_length=50)

    def __str__(self):
        return f"{self.brand} {self.model}"


class Ownership(models.Model):
    owner = models.ForeignKey(Owner, on_delete=models.CASCADE, related_name="ownerships")
    car = models.ForeignKey(Car, on_delete=models.CASCADE, related_name="ownerships")
    acquired_at = models.DateField()

    class Meta:
        constraints = [models.UniqueConstraint(fields=["owner", "car"], name="unique_car_owner")]
